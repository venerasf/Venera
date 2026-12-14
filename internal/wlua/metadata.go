/*
This file define functions o handle metadata of a in use script
*/
package wlua

import (
	"fmt"
	"venera/internal/types"

	"github.com/yuin/gluamapper"
	lua "github.com/yuin/gopher-lua"
)

// Load metadata
func Meta(L *lua.LState) int {
	table, ok := L.GetGlobal("METADATA").(*lua.LTable)
	if !ok {
		L.RaiseError("METADATA must be a table")
		return 0
	}
	var current METADATA
	if err := gluamapper.Map(table, &current); err != nil {
		L.RaiseError("Failed to load script metadata: %v", err)
		return 0
	}
	current.TAGS = types.UniqueTags(current.TAGS)
	Metad = current
	return 1
}

func MetaShow() {
	println("## AUTHOR/S ##")
	MetaListAuthors()
	println("\n## TAGS ##")
	MetaListCats()
	println("\n## INFO ##")
	MetaShowInfo()
}

func MetaListAuthors() {
	for i := range Metad.AUTHOR {
		fmt.Printf("%d) %s\n", i+1, Metad.AUTHOR[i])
	}
}

func MetaListCats() {
	for i := range Metad.TAGS {
		fmt.Printf("%d) %s\n", i+1, Metad.TAGS[i])
	}
}

func MetaShowInfo() {
	println(Metad.INFO)
}
