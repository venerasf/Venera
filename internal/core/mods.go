// This file for working with modules/script
// like list modules, search for a module, etc...

// Functions must have SC prefix
package core

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"venera/internal/constants"
	"venera/internal/types"
	"venera/internal/utils"

	"github.com/c-bata/go-prompt"
	"github.com/cheynewallace/tabby"
)

var ScriptSuggestions *[]prompt.Suggest // script list with descriptions
var SCTAG []types.ScriptTAGInfo         // script list with tags and infos,
// it will be in memory for later use.

// Rebuild both views from the same snapshot of the script directory.
func SCLoadScripts(p types.Profile) {
	paths := SCGetPath(p)
	catalog := make([]types.ScriptTAGInfo, 0, len(paths))
	suggestions := make([]prompt.Suggest, 0, len(paths))
	for _, path := range paths {
		entry, err := readCatalogEntry(path)
		if err != nil {
			utils.PrintErr(err)
		}
		catalog = append(catalog, entry)
		suggestions = append(suggestions, prompt.Suggest{Text: entry.Path, Description: entry.Info})
	}
	SCTAG = catalog
	ScriptSuggestions = &suggestions
}

func SCGetPath(p types.Profile) []string {
	var paths []string
	err := filepath.WalkDir(p.Globals["root"], func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			if !os.IsNotExist(err) {
				utils.PrintErr(err)
			}
			return nil
		}
		ext := filepath.Ext(path)
		if entry.IsDir() || (ext != ".lua" && ext != ".vnr") {
			return nil
		}
		info, err := os.Stat(path)
		if err == nil && info.Mode().IsRegular() {
			paths = append(paths, path)
		}
		return nil
	})
	if err != nil {
		utils.PrintErr(err)
	}
	return paths
}

// Use for search functions
// TODO: Use `strings.ToLower()` to match strings without case sensitive
func SCListScripts(p types.Profile, key []string) {
	if len(key) == 1 {
		printAllScripts()
	} else if (key[1] == "all" || key[1] == "a") && len(key) >= 2 {
		printAllScripts()
	} else if (key[1] == "match:path" || key[1] == "m:path" || key[1] == "m:p" || key[1] == "match:p") && len(key) >= 3 {
		printMatchingScripts(func(sc types.ScriptTAGInfo) bool {
			return strings.Contains(strings.ToLower(sc.Path), strings.ToLower(key[2]))
		})
	} else if (key[1] == "match:description" || key[1] == "m:description" || key[1] == "m:d" || key[1] == "match:d") && len(key) >= 3 {
		printMatchingScripts(func(sc types.ScriptTAGInfo) bool {
			return strings.Contains(sc.Info, key[2])
		})
	} else if (key[1] == "match" || key[1] == "m") && len(key) >= 3 {
		printMatchingScripts(func(sc types.ScriptTAGInfo) bool {
			return strings.Contains(sc.Path, key[2]) || strings.Contains(sc.Info, key[2])
		})
	} else if (key[1] == "tag" || key[1] == "t") && len(key) == 2 {
		print("\n")
		fmt.Println("AVAILABLE TAGS:\n", TagsJoinALL())
		print("\n")
	} else if (key[1] == "tag" || key[1] == "t") && len(key) >= 3 {
		printMatchingTags(key[2:])
	} else {
		printScriptSuggestions()
	}
}

// printAllScripts displays all scripts in a table
func printAllScripts() {
	t := tabby.New()
	t.AddHeader("COUNT", "PATH", "DESCRIPTION", "TAGS")
	for i, sc := range SCTAG {
		t.AddLine(i+1, sc.Path, sc.Info, JoinTgs(sc.Tag))
	}
	print("\n")
	t.Print()
	print("\n")
}

// printMatchingScripts displays scripts matching a filter function
func printMatchingScripts(matchFunc func(types.ScriptTAGInfo) bool) {
	t := tabby.New()
	t.AddHeader("COUNT", "PATH", "DESCRIPTION", "TAGS")
	for i, sc := range SCTAG {
		if matchFunc(sc) {
			t.AddLine(i+1, sc.Path, sc.Info, JoinTgs(sc.Tag))
		}
	}
	print("\n")
	t.Print()
	print("\n")
}

// printMatchingTags displays scripts matching specific tags
func printMatchingTags(searchTags []string) {
	t := tabby.New()
	t.AddHeader("COUNT", "PATH", "INFO", "TAG")
	for x, tag := range SCTAG {
		for i := range tag.Tag {
			for _, j := range searchTags {
				if strings.Contains(strings.ToLower(tag.Tag[i]), strings.ToLower(j)) {
					tags := strings.Join(tag.Tag, ", ")
					if len(tags) < 20 {
						t.AddLine(x+1, tag.Path, tag.Info, tags)
					} else {
						t.AddLine(x+1, tag.Path, tag.Info, tags[:20]+"...")
					}
					break
				}
			}
		}
	}
	print("\n")
	t.Print()
	print("\n")
}

// printScriptSuggestions displays script suggestions in a table
func printScriptSuggestions() {
	t := tabby.New()
	t.AddHeader("COUNT", "PATH", "DESCRIPTION")
	if ScriptSuggestions != nil {
		for i, suggestion := range *ScriptSuggestions {
			t.AddLine(i+1, suggestion.Text, suggestion.Description)
		}
	}
	print("\n")
	t.Print()
	print("\n")
}

func JoinTgs(tags []string) string {
	text := []rune(strings.Join(tags, ","))
	if len(text) > constants.MaxInfoDisplayLength {
		text = text[:constants.MaxInfoDisplayLength]
	}
	return string(text)
}

// Create a string with all tags from all scripts
func TagsJoinALL() string {
	t := []string{}
	for _, j := range SCTAG {
		t = append(t, j.Tag...)
	}
	sort.Strings(t)

	allKeys := make(map[string]bool)
	list := []string{}
	for _, item := range t {
		if _, value := allKeys[item]; !value {
			allKeys[item] = true
			list = append(list, item)
		}
	}
	return strings.Join(list, ",")
}

func SCInfoForChaining(p types.Profile) {
	m := make(map[string]bool)
	utils.PrintSuccs("Listing loaded scripts.")
	for i := range p.Scriptslist {
		if !m[p.Scriptslist[i]] {
			m[p.Scriptslist[i]] = true
			fmt.Println("- " + p.Scriptslist[i])
		}
	}
}
