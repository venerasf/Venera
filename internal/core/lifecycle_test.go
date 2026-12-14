package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"venera/internal/types"
	"venera/internal/wlua"
)

// Run the registered command and capture the diagnostic visible in the prompt.
func commandResult(t *testing.T, p *types.Profile, args ...string) (int, string) {
	t.Helper()
	output, err := os.CreateTemp(t.TempDir(), "output")
	if err != nil {
		t.Fatal(err)
	}
	defer output.Close()
	old := os.Stdout
	os.Stdout = output
	defer func() { os.Stdout = old }()
	status := Mapping[args[0]].Call(args, p)
	data, err := os.ReadFile(output.Name())
	if err != nil {
		t.Fatal(err)
	}
	return status, string(data)
}

func TestLuaLifecycleErrorsAtPrompt(t *testing.T) {
	root := t.TempDir()
	p := &types.Profile{Globals: map[string]string{"root": root}}
	prefix := LivePrefixState
	t.Cleanup(func() {
		FreeScript(p)
		LivePrefixState = prefix
	})
	path := filepath.Join(root, "fixture.lua")
	writeFixture(t, path, `
VARS = {LABEL = {VALUE = "default"}}
function Init() LoadVars(VARS) end
function Main() error("run failed") end
`)
	if status, msg := commandResult(t, p, "use", path); status != 0 || !p.SSet {
		t.Fatalf("use failed: %s", msg)
	}
	status, msg := commandResult(t, p, "run")
	if status == 0 || !strings.Contains(msg, path) || !strings.Contains(msg, "Main()") || !strings.Contains(msg, "run failed") {
		t.Fatalf("run returned %d, %q", status, msg)
	}

	writeFixture(t, path, `
VARS = {PARTIAL = {VALUE = "partial"}}
function Init() LoadVars(VARS) error("init failed") end
`)
	status, msg = commandResult(t, p, "reload", "script")
	if status == 0 || !strings.Contains(msg, path) || !strings.Contains(msg, "Init()") || !strings.Contains(msg, "init failed") {
		t.Fatalf("reload returned %d, %q", status, msg)
	}
	if p.SSet || p.State != nil || p.Script != "" || len(wlua.LoadVar) != 0 {
		t.Fatal("failed initialization left a selected script or partial variables")
	}

	writeFixture(t, path, `
VARS = {LABEL = {VALUE = "default"}}
function Init() LoadVars(VARS) end
function Main() observed = VARS.LABEL.VALUE end
`)
	p.Globals["LABEL"] = "from-global"
	cli := ProfAux{p: p}
	cli.Execute("use " + path)
	if !p.SSet || p.State == nil {
		t.Fatal("could not select the corrected script")
	}
	cli.Execute("run")
	if got := p.State.GetGlobal("observed").String(); got != "from-global" {
		t.Fatalf("global setting = %q", got)
	}
	cli.Execute("set LABEL edited")
	cli.Execute("run")
	if got := p.State.GetGlobal("observed").String(); got != "edited" {
		t.Fatalf("script setting = %q", got)
	}
}

func TestTaggedRunReportsEachFailedHook(t *testing.T) {
	root := t.TempDir()
	first := filepath.Join(root, "first.lua")
	second := filepath.Join(root, "second.lua")
	writeFixture(t, first, `function Init() error("init failed") end
function Main() error("unexpected main") end`)
	writeFixture(t, second, `VARS = {}
function Init() end
function Main() error("main failed") end`)
	p := &types.Profile{Chain: true, Scriptslist: []string{first, second}}
	status, msg := commandResult(t, p, "run")
	if status == 0 || strings.Contains(msg, "unexpected main") {
		t.Fatalf("tagged run returned %d, %q", status, msg)
	}
	for _, want := range []string{first, "init failed", second, "main failed"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("missing %q in %q", want, msg)
		}
	}
}
