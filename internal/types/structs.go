package types

import (
	"venera/internal/db"

	lua "github.com/yuin/gopher-lua"
)

// Main profile holds users configs
type Profile struct {
	Prompt       string
	Script       string   // script path
	Scriptslist  []string // selected catalog paths, in catalog order
	SelectedTags TagSet   // folded whole tag names used to select this group
	BPath        string   // Base path, replaced to globals[root] instead

	Globals map[string]string // Script Global variables
	State   *lua.LState
	SSet    bool // Script setted to validate if there is a script loaded
	Chain   bool // Store the info, if it is running in tags mode

	Database *db.DBDef // Database for persistence data
}

type ScriptTAGInfo struct {
	Path string
	Tag  []string
	Info string
}

/*
The following struct define the patter of a command.
*/
type Command struct {
	Call   func([]string, *Profile) int // Callback entrypoint
	Usage  func([]string)               // help function callback
	Desc   string                       // hight level description.
	Prompt [][]string                   // Prompt help and auto-complete for subcommands
}
