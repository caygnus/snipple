// Command check fails a Go test that never calls the code under test, which
// means it asserts a constant, a default, a tag or a struct's shape.
//
// Run from server/: go run ../tooling/go-tests/check.go
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// bypass goes on its own line above a test, with a reason.
const bypass = "//lint:static-test "

// plain packages whose functions only format or compare; calling them is not logic under test.
var plain = map[string]bool{
	"fmt": true, "strings": true, "errors": true, "reflect": true, "slices": true,
	"maps": true, "strconv": true, "bytes": true, "os": true, "cmp": true,
}

// builtins that are not logic under test.
var builtins = map[string]bool{
	"len": true, "cap": true, "make": true, "new": true, "append": true, "string": true,
	"int": true, "int64": true, "float64": true, "byte": true, "panic": true, "copy": true,
	"delete": true, "min": true, "max": true,
}

func main() {
	var failures []string

	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, "_test.go") {
			return err
		}

		if strings.Contains(filepath.ToSlash(path), "internal/api/dto/") {
			failures = append(failures, path+": DTOs get no tests; test the service or handler that uses them")

			return nil
		}

		failures = append(failures, check(path)...)

		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	if len(failures) > 0 {
		fmt.Fprintln(os.Stderr, strings.Join(failures, "\n"))
		fmt.Fprintln(os.Stderr, "A test must call the service or business logic it tests, not assert static rules, defaults or DTO shapes.")
		fmt.Fprintln(os.Stderr, "Only for a real exception, put //lint:static-test <reason> on the line above the test.")
		os.Exit(1)
	}
}

func check(path string) []string {
	fset := token.NewFileSet()

	file, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
	if err != nil {
		return []string{fmt.Sprintf("%s: %v", path, err)}
	}

	var out []string

	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || !strings.HasPrefix(fn.Name.Name, "Test") || hasBypass(fn) {
			continue
		}

		if !callsLogic(fn.Body) {
			out = append(out, fmt.Sprintf("%s:%d: %s calls no code under test", path, fset.Position(fn.Pos()).Line, fn.Name.Name))
		}
	}

	return out
}

func hasBypass(fn *ast.FuncDecl) bool {
	if fn.Doc == nil {
		return false
	}

	for _, c := range fn.Doc.List {
		if strings.HasPrefix(c.Text, bypass) && strings.TrimSpace(strings.TrimPrefix(c.Text, bypass)) != "" {
			return true
		}
	}

	return false
}

// callsLogic reports whether body calls anything besides t's methods, builtins and plain std helpers.
func callsLogic(body *ast.BlockStmt) bool {
	found := false

	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || found {
			return !found
		}

		switch fun := call.Fun.(type) {
		case *ast.Ident:
			found = !builtins[fun.Name]
		case *ast.SelectorExpr:
			root := fun.X
			for {
				if sel, ok := root.(*ast.SelectorExpr); ok {
					root = sel.X
				} else if inner, ok := root.(*ast.CallExpr); ok {
					root = inner.Fun
				} else {
					break
				}
			}

			id, isIdent := root.(*ast.Ident)
			found = !isIdent || (!plain[id.Name] && id.Name != "t" && id.Name != "b")
		}

		return !found
	})

	return found
}
