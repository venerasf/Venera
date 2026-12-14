package wlua

import (
	"fmt"
	"venera/internal/types"
	"venera/internal/utils"

	libs "github.com/venerasf/go-lua-libs"
	lua "github.com/yuin/gopher-lua"
)

// TODO: Create a sctruct and mas to methods or as var, i don't like globals
// This global var receives metadata from the running script
var (
	Metad METADATA
	// Global variable vars
	LoadVar = make(map[string]VarDef)
	LuaProf *types.Profile
)

func loadLibs(l *lua.LState) {
	libs.Preload(l)
	// l.PreloadModule("lio",lio.Loader)
}

func setBindings(l *lua.LState, p *types.Profile, path string) {
	l.SetGlobal("RandomString", l.NewFunction(RandomString))

	// PrettyPrints
	l.SetGlobal("PrintSuccs", l.NewFunction(PrintSuccs))
	l.SetGlobal("PrintErr", l.NewFunction(PrintErr))
	l.SetGlobal("PrintInfo", l.NewFunction(PrintInfo))
	l.SetGlobal("PrintSuccsln", l.NewFunction(PrintSuccsln))
	l.SetGlobal("PrintErrln", l.NewFunction(PrintErrln))
	l.SetGlobal("PrintInfoln", l.NewFunction(PrintInfoln))
	l.SetGlobal("Print", l.NewFunction(Print))
	l.SetGlobal("Println", l.NewFunction(Println))
	l.SetGlobal("LogMsg", l.NewFunction(func(state *lua.LState) int {
		utils.LogMsg(p.Globals["logfile"], state.ToInt(1), path, state.ToString(2))
		return 1
	}))

	// Input/prompt
	l.SetGlobal("Input", l.NewFunction(Input))
	// Open file
	l.SetGlobal("Open", l.NewFunction(Open))

	l.SetGlobal("Meta", l.NewFunction(Meta))
	l.SetGlobal("LoadVars", l.NewFunction(LoadVars))
	l.SetGlobal("Call", l.NewFunction(Calls))
	loadLibs(l)
}

func callHook(l *lua.LState, path, name string) error {
	err := l.CallByParam(lua.P{Fn: l.GetGlobal(name), NRet: 0, Protect: true})
	if err != nil {
		return fmt.Errorf("%s: %s(): %w", path, name, err)
	}
	return nil
}

func loadInitialized(l *lua.LState, p *types.Profile) error {
	path := p.Script
	setBindings(l, p, path)
	if err := l.DoFile(path); err != nil {
		return fmt.Errorf("loading %s: %w", path, err)
	}
	return callHook(l, path, "Init")
}

func LuaInitUniq(p *types.Profile) (*lua.LState, error) {
	LuaProf = p
	l := lua.NewState()
	if err := loadInitialized(l, p); err != nil {
		l.Close()
		LuaFreeScript()
		return nil, err
	}
	SetFromVarsScriptGlobals(l, p)
	return l, nil
}

func LuaRunUniq(l *lua.LState, path string) error {
	return callHook(l, path, "Main")
}

func LuaRunChaining(p *types.Profile) bool {
	success := true
	for _, path := range p.Scriptslist {
		p.Script = path
		if err := LuaInitChain(p); err != nil {
			utils.PrintErr(err)
			success = false
		}
	}
	return success
}

func LuaInitChain(p *types.Profile) error {
	l := lua.NewState()
	defer l.Close()

	if p.Globals["VERBOSE"] == "true" {
		println("-> " + p.Script)
	}
	if err := loadInitialized(l, p); err != nil {
		return err
	}
	SetFromGlobals(l, p)
	return LuaRunUniq(l, p.Script)
}

func LuaFreeScript() {
	LoadVar = make(map[string]VarDef)
	Metad = METADATA{}
	if LuaProf != nil {
		LuaProf.State = nil
	}
}
