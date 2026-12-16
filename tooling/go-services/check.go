package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const root = "internal/service"

const allUsers = "//lint:all-users "

var userRoots = []string{"internal/analytics", "internal/api", "internal/app", "internal/domain", "internal/repository", "internal/service", "internal/types"}

type declared struct {
	structs      map[string]token.Position
	methods      map[string][]string
	constructors map[string]ast.Expr
}

func main() {
	packages := map[string]*declared{}
	fset := token.NewFileSet()

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}

		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}

		dir := filepath.Dir(path)
		if packages[dir] == nil {
			packages[dir] = &declared{structs: map[string]token.Position{}, methods: map[string][]string{}, constructors: map[string]ast.Expr{}}
		}

		packages[dir].read(fset, file)

		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	var failures []string

	for dir, pkg := range packages {
		failures = append(failures, pkg.check(dir)...)
	}

	for _, dir := range userRoots {
		found, err := userParams(fset, dir)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}

		failures = append(failures, found...)
	}

	if len(failures) == 0 {
		return
	}

	sort.Strings(failures)
	fmt.Fprintln(os.Stderr, strings.Join(failures, "\n"))
	fmt.Fprintln(os.Stderr, "Each service package has one service: type ItemService interface, type itemService struct, func NewItemService(...) ItemService (decision 69).")
	os.Exit(1)
}

func userParams(fset *token.FileSet, dir string) ([]string, error) {
	var failures []string

	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || strings.Contains(filepath.ToSlash(path), "/dbgen/") {
			return err
		}

		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution|parser.ParseComments)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}

		failures = append(failures, allUsersCalls(fset, file)...)

		ast.Inspect(file, func(n ast.Node) bool {
			if spec, ok := n.(*ast.TypeSpec); ok {
				failures = append(failures, boolFilterFields(fset, spec)...)
			}

			fn, ok := n.(*ast.FuncType)
			if !ok || len(fn.Params.List) == 0 || selector(fn.Params.List[0].Type) != "context.Context" {
				return true
			}

			for _, field := range fn.Params.List[1:] {
				for _, name := range field.Names {
					if selector(field.Type) == "uuid.UUID" && (name.Name == "userID" || name.Name == "uid" || name.Name == "user") {
						pos := fset.Position(name.Pos())
						failures = append(failures, fmt.Sprintf("%s:%d: %s is passed next to ctx: read types.UserID(ctx), and switch user with types.WithUserID (decision 71)", filepath.ToSlash(pos.Filename), pos.Line, name.Name))
					}
				}
			}

			return true
		})

		return nil
	})

	return failures, err
}

func allUsersCalls(fset *token.FileSet, file *ast.File) []string {
	allowed := map[int]bool{}

	for _, group := range file.Comments {
		for _, c := range group.List {
			if reason, ok := strings.CutPrefix(c.Text, allUsers); ok && strings.TrimSpace(reason) != "" {
				allowed[fset.Position(c.Pos()).Line+1] = true
			}
		}
	}

	var failures []string

	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		method, ok := call.Fun.(*ast.SelectorExpr)
		if pos := fset.Position(call.Pos()); ok && strings.HasSuffix(method.Sel.Name, "AllUsers") && !allowed[pos.Line] {
			failures = append(failures, fmt.Sprintf("%s:%d: %s returns rows of every user: check that nothing from it reaches another user, then put %s<reason> on the line above (decision 82)", filepath.ToSlash(pos.Filename), pos.Line, method.Sel.Name, allUsers))
		}

		return true
	})

	return failures
}

func boolFilterFields(fset *token.FileSet, spec *ast.TypeSpec) []string {
	fields, ok := spec.Type.(*ast.StructType)
	if !ok || !strings.HasSuffix(spec.Name.Name, "Filter") {
		return nil
	}

	var failures []string

	for _, field := range fields.Fields.List {
		kind := field.Type
		if pointer, ok := kind.(*ast.StarExpr); ok {
			kind = pointer.X
		}

		if ident, ok := kind.(*ast.Ident); ok && ident.Name == "bool" {
			pos := fset.Position(field.Pos())
			failures = append(failures, fmt.Sprintf("%s:%d: %s has a boolean field: use a named enum type whose empty value is the default (decision 81)", filepath.ToSlash(pos.Filename), pos.Line, spec.Name.Name))
		}
	}

	return failures
}

func selector(expr ast.Expr) string {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return ""
	}

	pkg, ok := sel.X.(*ast.Ident)
	if !ok {
		return ""
	}

	return pkg.Name + "." + sel.Sel.Name
}

func (p *declared) read(fset *token.FileSet, file *ast.File) {
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}

				if _, ok := ts.Type.(*ast.StructType); ok {
					p.structs[ts.Name.Name] = fset.Position(ts.Pos())
				}
			}
		case *ast.FuncDecl:
			if d.Recv != nil {
				p.methods[typeName(d.Recv.List[0].Type)] = append(p.methods[typeName(d.Recv.List[0].Type)], d.Name.Name)
			} else if d.Type.Results != nil {
				p.constructors[d.Name.Name] = d.Type.Results.List[0].Type
			}
		}
	}
}

func (p *declared) check(dir string) []string {
	var failures, services []string

	for name, pos := range p.structs {
		at := fmt.Sprintf("%s:%d", filepath.ToSlash(pos.Filename), pos.Line)

		if ast.IsExported(name) && p.exposesMethods(name) {
			failures = append(failures, fmt.Sprintf("%s: %s is an exported struct with methods: make it private and expose an interface", at, name))
		}

		if strings.HasSuffix(name, "Service") {
			services = append(services, name)

			if !p.constructed(name) {
				failures = append(failures, fmt.Sprintf("%s: %s needs a constructor New%s%s that returns its interface", at, name, strings.ToUpper(name[:1]), name[1:]))
			}
		}
	}

	if len(services) > 1 {
		sort.Strings(services)
		failures = append(failures, fmt.Sprintf("%s: %d services in one package (%s): merge them, or make the extra ones helpers", filepath.ToSlash(dir), len(services), strings.Join(services, ", ")))
	}

	return failures
}

func (p *declared) constructed(service string) bool {
	for name, result := range p.constructors {
		if _, pointer := result.(*ast.StarExpr); !pointer && strings.EqualFold(name, "New"+service) {
			return true
		}
	}

	return false
}

func (p *declared) exposesMethods(name string) bool {
	exposed := false

	for _, method := range p.methods[name] {
		if method == "Work" {
			return false
		}

		exposed = exposed || ast.IsExported(method)
	}

	return exposed
}

func typeName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.StarExpr:
		return typeName(t.X)
	case *ast.IndexExpr:
		return typeName(t.X)
	case *ast.Ident:
		return t.Name
	default:
		return ""
	}
}
