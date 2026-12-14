package core

import (
	"venera/internal/utils"

	"github.com/cheynewallace/tabby"
	"github.com/yuin/gopher-lua/ast"
)

// Show declarations per script. The same variable can have different defaults.
func showTagOptions(paths []string) int {
	t := tabby.New()
	t.AddHeader("SCRIPT", "VARIABLE", "DECLARED DEFAULT", "REQUIRED", "DESCRIPTION")
	status := 0
	for _, path := range paths {
		vars, err := readDeclaredTable(path, "VARS")
		if err != nil {
			utils.PrintErr(err)
			status = 1
			continue
		}
		if vars == nil {
			t.AddLine(path, "", "", "", "No literal VARS declaration")
			continue
		}
		if len(vars.Fields) == 0 {
			t.AddLine(path, "", "", "", "No declared options")
		}
		for _, field := range vars.Fields {
			name := literalOptionText(field.Key)
			def, ok := field.Value.(*ast.TableExpr)
			if !ok {
				t.AddLine(path, name, "<computed>", "", "")
				continue
			}
			required := catalogField(def, "REQUIRED")
			if required == nil {
				required = catalogField(def, "NEEDED")
			}
			t.AddLine(path, name, literalOptionText(catalogField(def, "VALUE")),
				literalOptionText(required), literalOptionText(catalogField(def, "DESCRIPT")))
		}
	}
	t.Print()
	return status
}

func literalOptionText(expr ast.Expr) string {
	switch value := expr.(type) {
	case nil:
		return ""
	case *ast.StringExpr:
		return value.Value
	case *ast.NumberExpr:
		return value.Value
	case *ast.TrueExpr:
		return "true"
	case *ast.FalseExpr:
		return "false"
	case *ast.NilExpr:
		return "nil"
	default:
		return "<computed>"
	}
}
