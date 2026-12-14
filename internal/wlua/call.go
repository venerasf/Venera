package wlua

import (
	"github.com/yuin/gluamapper"
	lua "github.com/yuin/gopher-lua"
)

// This functions allows to run script from within other script.
func Calls(l *lua.LState) int {
	if LuaProf == nil {
		l.RaiseError("Call requires a script profile")
		return 0
	}
	// Chain global var disable chaining execution, disallowing calls.
	if LuaProf.Globals["chain"] == "off" || LuaProf.Globals["chain"] == "false" {
		return 1
	}

	newFileVars := new(map[string]VarDef)
	newFile := lua.NewState()
	defer newFile.Close()
	path := l.CheckString(1)
	setBindings(newFile, LuaProf, path)
	if err := newFile.DoFile(path); err != nil {
		l.RaiseError("loading %s: %v", path, err)
		return 0
	}

	if err := gluamapper.Map(l.GetGlobal("Vars").(*lua.LTable), &newFileVars); err != nil {
		l.RaiseError("Failed to map variables for chained script call: %v", err)
		return 0
	}

	// TODO: test it better
	for key, value := range *newFileVars {
		lvalue := newFile.GetGlobal("VARS")
		lvalue1 := newFile.GetField(lvalue, key)
		newValue := lua.LString(value.VALUE)
		newFile.SetField(lvalue1, "VALUE", newValue)

		//newFile.DoString("Vars."+key+".VALUE=\""+value.VALUE+"\"")
	}

	if err := LuaRunUniq(newFile, path); err != nil {
		l.RaiseError("%v", err)
		return 0
	}
	return 1
}
