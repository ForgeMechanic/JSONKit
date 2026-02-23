package jsonkit

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// Guardrail: root facade and exp engine runtime code must not introduce
// explicit panic(...) calls. Stdlib panic parity belongs only in compat/json.
func TestNoExplicitPanicsInRootOrExpRuntime(t *testing.T) {
	fset := token.NewFileSet()
	violations := make([]string, 0)

	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		if filepath.Ext(path) != ".go" || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		slash := filepath.ToSlash(path)
		// Include module-root package files and exp/* runtime files only.
		if strings.Contains(slash, "/") && !strings.HasPrefix(slash, "exp/") {
			return nil
		}

		fileNode, parseErr := parser.ParseFile(fset, path, nil, 0)
		if parseErr != nil {
			return parseErr
		}

		ast.Inspect(fileNode, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			id, ok := call.Fun.(*ast.Ident)
			if !ok || id.Name != "panic" {
				return true
			}
			pos := fset.Position(call.Pos())
			violations = append(violations, pos.String())
			return true
		})

		return nil
	})
	if err != nil {
		t.Fatalf("panic contract walk failed: %v", err)
	}
	if len(violations) > 0 {
		t.Fatalf("explicit panic(...) calls found in root/exp runtime code: %v", violations)
	}
}
