package core

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"

	"venera/internal/types"

	"github.com/c-bata/go-prompt"
)

func TestTagCommands(t *testing.T) {
	root := t.TempDir()
	p := &types.Profile{Globals: map[string]string{"root": root}}
	oldTags := tagSuggestions
	t.Cleanup(func() { tagSuggestions = oldTags })
	savedCatalog, savedSuggestions, prefix := SCTAG, ScriptSuggestions, LivePrefixState
	t.Cleanup(func() {
		FreeScript(p)
		SCTAG, ScriptSuggestions, LivePrefixState = savedCatalog, savedSuggestions, prefix
	})

	loaded := filepath.Join(root, "loaded")
	ran := filepath.Join(root, "ran")
	logPath := filepath.Join(root, "messages.log")
	p.Globals["logfile"] = logPath
	mod := filepath.Join(root, "a.lua")
	writeFixture(t, mod, fmt.Sprintf(`
METADATA = {TAGS={"ScanNeR","Example","extra","SCANNER","EXAMPLE","  ","文文文文文文文文文文"}}
VARS = { LABEL={VALUE="first", NEEDED="yes", DESCRIPT="local label"} }
local loaded = assert(io.open(%q, "a"))
loaded:write("loaded\n"); loaded:close()
function Init() end
function Main()
  LogMsg(0, "fixture ran")
  local file = assert(io.open(%q, "a"))
  file:write("ran\n"); file:close()
end`, loaded, ran))
	other := filepath.Join(root, "b.vnr")
	writeFixture(t, other, `METADATA = {TAGS={"scanner","example"}}
VARS = {LABEL={VALUE="second"}, COUNT={VALUE=2}, NOTE={VALUE=getNote()}}`)
	manual := filepath.Join(root, "manual.lua")
	writeFixture(t, manual, `METADATA = {TAGS={"example","manual"}}`)

	cli := ProfAux{p: p}
	cli.Execute("reload root")
	t.Run("search lists each matching script once", func(t *testing.T) {
		_, out := commandResult(t, p, "search", "tag", "EX", "ex", "文")
		for _, path := range []string{mod, other, manual} {
			if strings.Count(out, path) != 1 {
				t.Errorf("expected one row for %s in %q", path, out)
			}
		}
		if !utf8.ValidString(out) || !strings.Contains(out, "文文文文文文文文文文") {
			t.Errorf("tag search lost tag text in %q", out)
		}
	})
	t.Run("tag names and search completion follow the catalog", func(t *testing.T) {
		_, out := commandResult(t, p, "search", "tags")
		if !strings.Contains(out, "Example, extra, manual, ScanNeR, 文文文文文文文文文文") {
			t.Fatalf("unexpected tag list: %q", out)
		}
		buffer := prompt.NewBuffer()
		buffer.InsertText("SeArCh   TaG ignored EX", false, true)
		if names := cli.completer(*buffer.Document()); len(names) != 2 || names[0].Text != "Example" || names[1].Text != "extra" {
			t.Fatalf("unexpected suggestions: %v", names)
		}
		_, out = commandResult(t, p, "search", "tag", "", "absent")
		if !strings.Contains(out, "No matching tags") {
			t.Fatalf("empty term matched an unrelated tag: %q", out)
		}
	})
	t.Run("no match leaves the prompt unselected", func(t *testing.T) {
		for _, query := range []string{"ex", "ABSENT", "MANUAL"} {
			status, _ := commandResult(t, p, "use", "tag", query)
			if status == 0 || p.Chain || len(p.Scriptslist) != 0 {
				t.Errorf("unexpected selection for %q, status %d, paths %v", query, status, p.Scriptslist)
			}
		}
	})
	t.Run("group inspection is read only", func(t *testing.T) {
		cli.Execute("UsE   TaGs EXAMPLE\textra Example")
		if len(p.SelectedTags) != 2 || p.Prompt != "(EXAMPLE,extra)>> " {
			t.Fatalf("duplicate requested tags in selection: %v, prompt %q", p.SelectedTags, p.Prompt)
		}
		if want := []string{mod, other}; !reflect.DeepEqual(p.Scriptslist, want) {
			t.Errorf("selected paths = %v, want %v", p.Scriptslist, want)
		}
		_, info := commandResult(t, p, "info")
		for _, path := range p.Scriptslist {
			if strings.Count(info, path) != 1 {
				t.Fatalf("info disagrees with the selection: %q", info)
			}
		}
		_, out := commandResult(t, p, "options")
		for _, value := range []string{mod, other, "first", "second", "yes", "COUNT", "NOTE", "<computed>"} {
			if !strings.Contains(out, value) {
				t.Errorf("missing declared option %q in %q", value, out)
			}
		}
		if _, err := os.Stat(loaded); !os.IsNotExist(err) {
			t.Errorf("inspection executed module code or could not check marker: %v", err)
		}
		cli.Execute("back")
		if p.Chain || len(p.Scriptslist) != 0 {
			t.Errorf("back kept a selection: %v", p.Scriptslist)
		}
	})
	t.Run("one run per selected catalog path", func(t *testing.T) {
		cli.Execute("use tag extra extra")
		cli.Execute("run")
		log, err := os.ReadFile(logPath)
		if err != nil || !strings.Contains(string(log), mod) || !strings.Contains(string(log), "fixture ran") {
			t.Errorf("module log = %q, error = %v", log, err)
		}
		data, err := os.ReadFile(ran)
		if err != nil || string(data) != "ran\n" {
			t.Errorf("run marker = %q, error = %v", data, err)
		}
		writeFixture(t, mod, `METADATA = {TAGS={"SCANNER", "EXTRA"}}`)
		writeFixture(t, filepath.Join(root, "new.lua"), `METADATA = {TAGS={"scanner", "extra"}}`)
		cli.Execute("reload root")
		if !p.Chain || !reflect.DeepEqual(p.Scriptslist, []string{mod}) {
			t.Fatalf("reload changed a valid selection: %v", p.Scriptslist)
		}
		writeFixture(t, mod, `METADATA = {TAGS={"extra"}}`)
		cli.Execute("reload root")
		if p.Chain || len(p.Scriptslist) != 0 {
			t.Error("catalog reload retained a stale tag selection")
		}
	})
}
