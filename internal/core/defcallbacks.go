package core

import (
	"os"
	"strings"
	"venera/internal/pacman"
	"venera/internal/types"
	"venera/internal/utils"
	"venera/internal/wlua"
	//"github.com/c-bata/go-prompt"
)

func runBanner(cmds []string, profile *types.Profile) int {
	Banner()
	return 0
}

func isTagCommand(word string) bool {
	return strings.EqualFold(word, "tag") || strings.EqualFold(word, "tags") || strings.EqualFold(word, "t")
}

func runUse(cmds []string, profile *types.Profile) int {
	if profile.SSet || profile.Chain {
		utils.PrintErr("Leave the current selection with `back` first.")
		return 1
	}
	if len(cmds) < 2 {
		utils.PrintErr("Specify a script or a tag.")
		return 1
	}
	if isTagCommand(cmds[1]) {
		return useScriptTAG(profile, cmds[2:])
	}
	return useScript(profile, cmds[1])
}

// Exit from a script
func runOptions(cmds []string, profile *types.Profile) int {
	if profile.Chain {
		return showTagOptions(profile.Scriptslist)
	}
	if profile.SSet {
		wlua.VarsList()
	} else {
		utils.PrintErr("Must have script setted.")
		return 1
	}
	return 0
}

// Exit from a script
func runBack(cmds []string, profile *types.Profile) int {
	if profile.SSet || profile.Chain {
		FreeScript(profile)
	} else {
		utils.PrintErr("Must have script setted.")
		return 1
	}
	return 0
}

func runInfo(cmds []string, profile *types.Profile) int {
	if profile.SSet || profile.Chain {
		// Displays information
		if profile.Chain {
			SCInfoForChaining(*profile)
		} else {
			wlua.MetaShow()
		}
	} else {
		utils.PrintErr("Must have script setted.")
		return 1
	}
	return 0
}

func runSearch(cmds []string, profile *types.Profile) int {
	// Searches a script
	SCListScripts(*profile, cmds)
	return 0
}

func runRunScript(cmds []string, profile *types.Profile) int {
	if profile.Chain {
		if !wlua.LuaRunChaining(profile) {
			return 1
		}
		return 0
	}
	if !profile.SSet || profile.State == nil {
		utils.PrintErr("Select a script before running it.")
		return 1
	}
	if err := wlua.LuaRunUniq(profile.State, profile.Script); err != nil {
		utils.PrintErr(err)
		return 1
	}
	return 0
}

func runSet(cmds []string, profile *types.Profile) int {
	if profile.Chain {
		utils.PrintErr("This command requires a single selected script.")
		return 1
	}
	if profile.SSet {
		// Sets a variable for the script
		if len(cmds) < 3 {
			utils.PrintErr("Invalid arguments.")
		} else if profile.State == nil {
			utils.PrintErr("Script state not initialized.")
		} else {
			wlua.SetVarValue(profile.State, cmds[1], strings.Join(cmds[2:], " "))
		}
	} else {
		utils.PrintErr("Must have script setted.")
	}
	return 0
}

func runHelp(cmds []string, p *types.Profile) int {
	if len(cmds) >= 2 {
		/*
			If there are more arguments the callback usage function is called.
			Search for the structure that describes the command that `help` is being called.
			Certify that command exists comparing the pointer with nil.
			Run the `usage` function.
		*/
		cmdPtr := Mapping[cmds[1]]
		if cmdPtr != nil {
			functionP := *cmdPtr
			if functionP.Usage == nil {
				utils.PrintAlert("The command does not have a valid usage callback.")
				utils.PrintLn(functionP.Desc)
			} else {
				functionP.Usage(cmds)
			}
		} else {
			utils.PrintAlert("The command does not have help menu.")
		}
	} else {
		CmdHelp()
	}
	return 0
}

func runVPM(cmds []string, profile *types.Profile) int {
	// TODO: Must not be executed with scrpt setted
	// TODO: Validate return code
	return pacman.VPMGetRemotePack(
		profile.Globals["repo"],
		profile.Globals["root"],
		profile.Globals["sign"],
		cmds,
		*profile.Database,
		profile.Globals["vpmvs"],
		profile.Globals["logfile"],
	)
}

func runExport(cmds []string, profile *types.Profile) int {
	// Exports a script
	if len(cmds) != 3 {
		utils.PrintErr("Invalid arguments.")
	} else {
		SCExportScript(*profile, cmds[1], cmds[2])
	}
	return 0
}

func runImport(cmds []string, profile *types.Profile) int {
	// Imports a script
	if len(cmds) != 3 {
		utils.PrintErr("Invalid arguments.")
	} else {
		SCImportScript(*profile, cmds[1], cmds[2])
	}
	return 0
}

func runExit(cmds []string, profile *types.Profile) int {
	// Exits the program
	HandleExit()
	os.Exit(0)
	return 0 // wont run
}

func runLua(cmds []string, profile *types.Profile) int {
	if profile.Chain {
		utils.PrintErr("This command requires a single selected script.")
		return 1
	}
	if profile.SSet {
		length := len(cmds)
		// Executes lua code
		if length < 2 {
			utils.PrintErr("Invalid arguments.")
		} else if profile.State == nil {
			utils.PrintErr("Script state not initialized.")
		} else {
			if err := profile.State.DoString(strings.Join(cmds[1:], " ")); err != nil {
				utils.PrintErr(err)
				return 1
			}
		}
	} else {
		utils.PrintErr("Must have script setted.")
	}
	return 0
}

func runReload(cmds []string, profile *types.Profile) int {
	if len(cmds) != 2 {
		utils.PrintErr("Invalid args.")
		return 1
	}

	if cmds[1] == "script" || cmds[1] == "s" {
		// Reloads the selected script
		if profile.SSet {
			return ReloadScript(profile)
		} else {
			utils.PrintErr("Not a valid command out from script.")
			return 1
		}
	} else if cmds[1] == "root" {
		SCLoadScripts(*profile)
		if profile.Chain {
			pruneTagSelection(profile)
		}
	}
	return 0
}

func useScript(p *types.Profile, path string) int {
	safePath, err := utils.ValidatePath(path, p.Globals["root"])
	if err != nil {
		utils.PrintErr("Invalid script path: " + err.Error())
		return 1
	}

	p.Script = safePath
	p.State, err = wlua.LuaInitUniq(p)
	if err != nil {
		p.Script = ""
		utils.PrintErr(err)
		return 1
	}
	p.SSet = true
	promptedPath := utils.HideBasePath(p.Globals["root"], safePath)
	p.Prompt = "(" + utils.HideLuaExtension(promptedPath) + ")>> "
	LivePrefixState.LivePrefix = p.Prompt
	LivePrefixState.IsEnable = true
	return 0
}

func FreeScript(p *types.Profile) {
	p.SSet = false
	p.Chain = false
	p.Scriptslist = nil
	p.SelectedTags = nil
	p.Script = ""
	if p.State != nil {
		p.State.Close()
		p.State = nil
	}
	wlua.LuaFreeScript()
	p.Prompt = "[*]>> "
	LivePrefixState.LivePrefix = p.Prompt
	LivePrefixState.IsEnable = true
}

func ReloadScript(p *types.Profile) int {
	path := p.Script
	utils.PrintSuccs("Freeing memory.")
	FreeScript(p)
	utils.PrintSuccs("Loading " + path)
	return useScript(p, path)
}

func useScriptTAG(p *types.Profile, terms []string) int {
	wanted := make(types.TagSet, len(terms))
	var names []string
	for _, tag := range terms {
		if strings.TrimSpace(tag) != "" && wanted.Add(tag) {
			names = append(names, tag)
		}
	}
	if len(names) == 0 {
		utils.PrintErr("Specify at least one tag.")
		return 1
	}

	var paths []string
	for _, entry := range SCTAG {
		if matchesTagSelection(entry.Tag, wanted) {
			paths = append(paths, entry.Path)
		}
	}
	if len(paths) == 0 {
		utils.PrintErr("No scanner-tagged script matched an exact tag name.")
		return 1
	}
	p.Scriptslist = paths
	p.SelectedTags = wanted
	p.Chain = true
	p.Prompt = "(" + JoinTgs(names) + ")>> "
	LivePrefixState.LivePrefix = p.Prompt
	LivePrefixState.IsEnable = true
	utils.PrintSuccs("Selected scripts: ", len(paths))
	return 0
}

// Keep selection exact even though catalog search accepts substrings.
func matchesTagSelection(tags []string, wanted types.TagSet) bool {
	var eligible, matches bool
	for _, tag := range tags {
		eligible = eligible || strings.EqualFold(tag, "scanner")
		matches = matches || wanted[types.TagKey(tag)]
	}
	return eligible && matches
}

// Refresh may remove members but must never add a new script to an active group.
func pruneTagSelection(p *types.Profile) {
	selected := make(map[string]bool, len(p.Scriptslist))
	for _, path := range p.Scriptslist {
		selected[path] = true
	}
	previous := len(p.Scriptslist)
	kept := p.Scriptslist[:0]
	for _, entry := range SCTAG {
		if selected[entry.Path] && matchesTagSelection(entry.Tag, p.SelectedTags) {
			kept = append(kept, entry.Path)
		}
	}
	p.Scriptslist = kept
	if len(kept) == 0 {
		FreeScript(p)
		utils.PrintLn("No selected scripts still match the catalog.")
	} else if len(kept) < previous {
		utils.PrintLn("Selected scripts remaining after reload: ", len(kept))
	}
}
