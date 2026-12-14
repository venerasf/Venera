package core

import (
	"os"
	"strings"

	"venera/internal/constants"
	"venera/internal/types"

	"github.com/yuin/gopher-lua/ast"
	"github.com/yuin/gopher-lua/parse"
)

// Read declarative metadata without starting a Lua VM during discovery.
func readCatalogEntry(path string) (types.ScriptTAGInfo, error) {
	empty := types.ScriptTAGInfo{Path: path, Info: "Nil info..."}
	file, err := os.Open(path)
	if err != nil {
		return empty, err
	}
	defer file.Close()
	statements, err := parse.Parse(file, path)
	if err != nil {
		return empty, err
	}

	// A later assignment replaces the whole table, even if its value is computed.
	var table *ast.TableExpr
	for _, statement := range statements {
		assign, ok := statement.(*ast.AssignStmt)
		if !ok {
			continue
		}
		for i, lhs := range assign.Lhs {
			name, ok := lhs.(*ast.IdentExpr)
			if !ok || name.Value != "METADATA" {
				continue
			}
			table = nil
			if i < len(assign.Rhs) {
				table, _ = assign.Rhs[i].(*ast.TableExpr)
			}
		}
	}
	if table == nil {
		return empty, nil
	}
	entry := empty
	if info, ok := catalogField(table, "INFO").(*ast.StringExpr); ok {
		entry.Info = info.Value
		text := []rune(info.Value)
		if len(text) > constants.MaxInfoDisplayLength {
			entry.Info = string(text[:constants.MaxInfoDisplayLength]) + "..."
		}
	}
	if tags, ok := catalogField(table, "TAGS").(*ast.TableExpr); ok {
		for _, item := range tags.Fields {
			if tag, ok := item.Value.(*ast.StringExpr); ok && item.Key == nil {
				entry.Tag = append(entry.Tag, tag.Value)
			}
		}
	}
	return entry, nil
}

func catalogField(table *ast.TableExpr, name string) ast.Expr {
	var value ast.Expr
	for _, field := range table.Fields {
		key, ok := field.Key.(*ast.StringExpr)
		if ok && strings.EqualFold(key.Value, name) {
			value = field.Value
		}
	}
	return value
}
