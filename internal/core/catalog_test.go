package core

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"venera/internal/types"
)

func writeFixture(t *testing.T, path, source string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestReloadRootReplacesCatalogWithoutRunningScripts(t *testing.T) {
	oldTags := tagSuggestions
	t.Cleanup(func() { tagSuggestions = oldTags })
	oldCatalog, oldSuggestions := SCTAG, ScriptSuggestions
	t.Cleanup(func() { SCTAG, ScriptSuggestions = oldCatalog, oldSuggestions })

	root := t.TempDir()
	marker := filepath.Join(root, "ran")
	path := filepath.Join(root, "example.lua")
	writeFixture(t, path, fmt.Sprintf(`
local file = assert(io.open(%q, "w"))
file:close()
-- METADATA = { TAGS = {"comment"} }
METADATA = { INFO = [=[local fixture]=], TAGS = {'one', "two"} }
`, marker))
	p := &types.Profile{Globals: map[string]string{"root": root}}
	cli := ProfAux{p: p}
	cli.Execute("reload root")
	cli.Execute("reload root")

	want := []types.ScriptTAGInfo{{Path: path, Info: "local fixture", Tag: []string{"one", "two"}}}
	if !reflect.DeepEqual(SCTAG, want) {
		t.Fatalf("catalog = %#v, want %#v", SCTAG, want)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("script ran during reload or marker could not be checked: %v", err)
	}

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(root, "other.vnr")
	writeFixture(t, other, `METADATA = {INFO = "new module", TAGS = computeTags()}`)
	cli.Execute("reload root")
	if len(SCTAG) != 1 || SCTAG[0].Path != other || SCTAG[0].Info != "new module" || len(SCTAG[0].Tag) != 0 {
		t.Fatalf("catalog after replacing script = %#v", SCTAG)
	}
	if len(*ScriptSuggestions) != 1 || (*ScriptSuggestions)[0].Text != other {
		t.Fatalf("completion after replacing script = %v", ScriptSuggestions)
	}
}
