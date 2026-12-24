package middleware

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// TestRoutesNameTheirOperation fails when a feature route is registered without
// Operation. Nothing else would notice: its logs would just lack the field.
//
// It reads the source because http.ServeMux cannot list its routes. Platform
// routes such as /health are registered outside transport/http and need no name.
func TestRoutesNameTheirOperation(t *testing.T) {
	routes := 0
	err := filepath.WalkDir("../../../services", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && entry.Name() == "node_modules" {
			return filepath.SkipDir
		}
		if !strings.Contains(filepath.ToSlash(path), "/transport/http/") ||
			!strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		files := token.NewFileSet()
		file, err := parser.ParseFile(files, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok || len(call.Args) != 2 || !isMethodCall(call, "mux", "HandleFunc", "Handle") {
				return true
			}
			routes++
			if handler, ok := call.Args[1].(*ast.CallExpr); !ok || !isMethodCall(handler, "middleware", "Operation") {
				t.Errorf("%s: wrap the handler of this route in middleware.Operation", files.Position(call.Pos()))
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("read services: %v", err)
	}
	if routes == 0 {
		t.Fatal("no routes found: the test looks in the wrong place")
	}
}

// isMethodCall reports whether call is receiver.name(...) for one of names.
func isMethodCall(call *ast.CallExpr, receiver string, names ...string) bool {
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	ident, ok := selector.X.(*ast.Ident)
	if !ok || ident.Name != receiver {
		return false
	}
	for _, name := range names {
		if selector.Sel.Name == name {
			return true
		}
	}
	return false
}
