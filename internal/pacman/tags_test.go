package pacman

import (
	"database/sql"
	"os"
	"reflect"
	"strings"
	"testing"

	"venera/internal/db"
)

func TestPackageTagsRoundTrip(t *testing.T) {
	conn, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetMaxOpenConns(1)
	if _, err := conn.Exec("CREATE TABLE script (path TEXT, tags TEXT, hash TEXT, version REAL, description TEXT, date DATETIME)"); err != nil {
		t.Fatal(err)
	}
	database := db.DBDef{DBConn: conn}
	target := Target{Script: "example.lua"}
	check := func(want []string) {
		t.Helper()
		stored, err := SelectScript(&database, target)
		if err != nil || !reflect.DeepEqual(stored.Tags, want) {
			t.Fatalf("stored tags = %#v, want %#v, error = %v", stored.Tags, want, err)
		}
	}
	target.Tags = []string{"Scope:Local", "文", "SCOPE:LOCAL", ""}
	if err := RegisterScript(&database, target); err != nil {
		t.Fatal(err)
	}
	check([]string{"Scope:Local", "文", ""})

	t.Run("search matches manifest tags", func(t *testing.T) {
		file, err := os.CreateTemp(t.TempDir(), "results")
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		old := os.Stdout
		os.Stdout = file
		defer func() { os.Stdout = old }()
		pack := Pack{Target: []Target{target, {Script: "other.lua", Tags: []string{"other"}}}}
		printPackageMatches(&database, pack, "LOCAL")
		data, err := os.ReadFile(file.Name())
		if err != nil || !strings.Contains(string(data), target.Script) || !strings.Contains(string(data), "Scope:Local") ||
			strings.Contains(string(data), "SCOPE:LOCAL") || strings.Contains(string(data), "other.lua") {
			t.Fatalf("package tag search = %q, error = %v", data, err)
		}
	})

	for _, tags := range [][]string{{"one", "two"}, nil, {"new:tag", "a,b"}} {
		target.Tags = tags
		if err := UpdateScript(&database, target); err != nil {
			t.Fatal(err)
		}
		check(tags)
	}

	for text, want := range map[string][]string{"legacy:tag": {"legacy", "tag"}, "Old:OLD": {"Old"}, "": nil, `["old"]`: {`["old"]`}} {
		if _, err := conn.Exec("UPDATE script SET tags = ?", text); err != nil {
			t.Fatal(err)
		}
		check(want)
	}
	if _, err := conn.Exec("UPDATE script SET tags = ?", []byte(`["Test:One","test:one"]`)); err != nil {
		t.Fatal(err)
	}
	check([]string{"Test:One"})
}
