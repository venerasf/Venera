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
	entry := types.ScriptTAGInfo{Path: path, Info: "Nil info..."}
	table, err := readDeclaredTable(path, "METADATA")
	if err != nil || table == nil {
		return entry, err
	}
	if info, ok := catalogField(table, "INFO").(*ast.StringExpr); ok {
		entry.Info = info.Value
		text := []rune(info.Value)
		if len(text) > constants.MaxInfoDisplayLength {
			entry.Info = string(text[:constants.MaxInfoDisplayLength]) + "..."
		}
	}
	if tags, ok := catalogField(table, "TAGS").(*ast.TableExpr); ok {
		seen := make(types.TagSet)
		for _, item := range tags.Fields {
			if tag, ok := item.Value.(*ast.StringExpr); ok && item.Key == nil && strings.TrimSpace(tag.Value) != "" && seen.Add(tag.Value) {
				entry.Tag = append(entry.Tag, tag.Value)
			}
		}
	}
	return entry, nil
}

func readDeclaredTable(path, name string) (*ast.TableExpr, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	statements, err := parse.Parse(file, path)
	if err != nil {
		return nil, err
	}

	// A later assignment replaces the whole table, even if its value is computed.
	var table *ast.TableExpr
	for _, statement := range statements {
		if local, ok := statement.(*ast.LocalAssignStmt); ok {
			for _, declared := range local.Names {
				if declared == name {
					return table, nil // Further assignments to this name are local.
				}
			}
		}
		assign, ok := statement.(*ast.AssignStmt)
		if !ok {
			continue
		}
		for i, lhs := range assign.Lhs {
			ident, ok := lhs.(*ast.IdentExpr)
			if !ok || ident.Value != name {
				continue
			}
			table = nil
			if i < len(assign.Rhs) {
				table, _ = assign.Rhs[i].(*ast.TableExpr)
			}
		}
	}
	return table, nil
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
