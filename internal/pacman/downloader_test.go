package pacman

import (
	"crypto/sha256"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"venera/internal/constants"
	"venera/internal/db"
)

func TestInstallAndUpdateRequireMatchingChecksum(t *testing.T) {
	home := t.TempDir()
	if err := os.Mkdir(filepath.Join(home, constants.VeneraDirName), 0700); err != nil {
		t.Fatal(err)
	}
	database := db.DBInit(home)
	defer database.Close()
	root := t.TempDir()
	target := Target{Script: "fixture.lua", Version: 1}
	path := filepath.Join(root, target.Script)
	first := []byte("return 1")
	second := []byte("return 2")
	target.Hash = fmt.Sprintf("%x", sha256.Sum256(first))
	if status := installDownloadedScript(&database, root, target, second, false); status == 0 {
		t.Fatal("accepted a mismatched first install")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("file after rejected install: %v", err)
	}
	if _, err := SelectScript(&database, target); err != sql.ErrNoRows {
		t.Fatalf("database record after rejected install: %v", err)
	}

	if status := installDownloadedScript(&database, root, target, first, false); status != 0 {
		t.Fatalf("valid install returned %d", status)
	}
	update := target
	update.Version++
	update.Hash = fmt.Sprintf("%x", sha256.Sum256(second))
	if status := installDownloadedScript(&database, root, update, []byte("unexpected contents"), true); status == 0 {
		t.Fatal("accepted a mismatched update")
	}
	checkInstalled := func(want Target, content []byte) {
		t.Helper()
		stored, err := SelectScript(&database, want)
		if err != nil || stored.Version != want.Version || stored.Hash != want.Hash {
			t.Fatalf("installed record = %+v, error = %v, want %+v", stored, err, want)
		}
		data, err := os.ReadFile(path)
		if err != nil || string(data) != string(content) {
			t.Fatalf("installed file = %q, error = %v, want %q", data, err, content)
		}
	}
	checkInstalled(target, first)
	if status := installDownloadedScript(&database, root, update, second, true); status != 0 {
		t.Fatalf("valid update returned %d", status)
	}
	checkInstalled(update, second)
}
