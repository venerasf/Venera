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
var tagSuggestions []prompt.Suggest
var SCTAG []types.ScriptTAGInfo // script list with tags and infos,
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
	tagSuggestions = catalogTagSuggestions(catalog)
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
	} else if isTagCommand(key[1]) {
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
func printMatchingTags(terms []string) {
	queries := types.NewTagSearch(terms)
	if len(queries) == 0 {
		if len(tagSuggestions) == 0 {
			fmt.Println("No tags in the local catalog.")
			return
		}
		names := make([]string, 0, len(tagSuggestions))
		for _, suggestion := range tagSuggestions {
			names = append(names, suggestion.Text)
		}
		fmt.Println("Available tags:", strings.Join(names, ", "))
		return
	}

	t := tabby.New()
	t.AddHeader("COUNT", "PATH", "INFO", "TAGS")
	count := 0
	for i, entry := range SCTAG {
		if queries.Matches(entry.Tag) {
			t.AddLine(i+1, entry.Path, entry.Info, strings.Join(entry.Tag, ", "))
			count++
		}
	}
	if count == 0 {
		fmt.Println("No matching tags.")
		return
	}
	t.Print()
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

func catalogTagSuggestions(catalog []types.ScriptTAGInfo) []prompt.Suggest {
	spellings := make(map[string]string)
	var keys []string
	for _, entry := range catalog {
		for _, tag := range entry.Tag {
			key := types.TagKey(tag)
			if _, seen := spellings[key]; !seen {
				spellings[key] = tag
				keys = append(keys, key)
			}
		}
	}
	sort.Strings(keys)
	tags := make([]prompt.Suggest, 0, len(keys))
	for _, key := range keys {
		tags = append(tags, prompt.Suggest{Text: spellings[key]})
	}
	return tags
}

func SCInfoForChaining(p types.Profile) {
	utils.PrintSuccs("Selected scripts: ", len(p.Scriptslist))
	for _, path := range p.Scriptslist {
		fmt.Println("- " + path)
	}
}
