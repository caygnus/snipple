package main

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const (
	bypass       = "//lint:untyped-const "
	baselinePath = "../tooling/go-consts/baseline.txt"
	minGroup     = 2
	maxTokenLen  = 40
)

var (
	enumLike = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.:/-]*$`)
	skipDirs = []string{"/dbgen/", "/migrations/", "/testdata/", "/node_modules/"}
)

type finding struct {
	key  string
	line int
	path string
	size int
}

func main() {
	printBaseline := len(os.Args) > 1 && os.Args[1] == "--print-baseline"
	baseline := readBaseline()
	seen := map[string]bool{}

	var fresh []string

	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		slash := "/" + filepath.ToSlash(path)
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || skipped(slash) {
			return err
		}

		found, perr := check(path)
		if perr != nil {
			return perr
		}

		for _, f := range found {
			seen[f.key] = true

			if printBaseline {
				fmt.Println(f.key)

				continue
			}

			if !baseline[f.key] {
				fresh = append(fresh, fmt.Sprintf("%s:%d: %d untyped string constants that look like a closed set (first: %s)", f.path, f.line, f.size, f.key[strings.LastIndex(f.key, ":")+1:]))
			}
		}

		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	if printBaseline {
		return
	}

	var stale []string

	for key := range baseline {
		if !seen[key] {
			stale = append(stale, key)
		}
	}

	sort.Strings(stale)

	for _, key := range stale {
		fmt.Fprintf(os.Stderr, "note: %s is fixed, remove it from tooling/go-consts/baseline.txt\n", key)
	}

	if len(fresh) > 0 {
		sort.Strings(fresh)
		fmt.Fprintln(os.Stderr, strings.Join(fresh, "\n"))
		fmt.Fprintln(os.Stderr, "Declare a named type (type Kind string) and type each constant (KindPost Kind = \"post\"), so a value of one set cannot be used as another.")
		fmt.Fprintln(os.Stderr, "Only when the values are not one closed set, put //lint:untyped-const <reason> on the line above const.")
		os.Exit(1)
	}
}

func skipped(slash string) bool {
	for _, dir := range skipDirs {
		if strings.Contains(slash, dir) {
			return true
		}
	}

	return false
}

func check(path string) ([]finding, error) {
	fset := token.NewFileSet()

	file, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	var out []finding

	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST || hasBypass(gen) {
			continue
		}

		for _, names := range byLeadWord(untypedTokens(gen)) {
			if len(names) >= minGroup {
				out = append(out, finding{
					key: filepath.ToSlash(path) + ":" + names[0], line: fset.Position(gen.Pos()).Line, path: filepath.ToSlash(path), size: len(names),
				})
			}
		}
	}

	return out, nil
}

func untypedTokens(gen *ast.GenDecl) []string {
	var names []string

	for _, spec := range gen.Specs {
		vs, ok := spec.(*ast.ValueSpec)
		if !ok || vs.Type != nil || len(vs.Names) != 1 || len(vs.Values) != 1 {
			continue
		}

		lit, ok := vs.Values[0].(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			continue
		}

		value, err := strconv.Unquote(lit.Value)
		if err != nil || len(value) > maxTokenLen || !enumLike.MatchString(value) {
			continue
		}

		names = append(names, vs.Names[0].Name)
	}

	return names
}

func byLeadWord(names []string) [][]string {
	var order []string

	groups := map[string][]string{}

	for _, name := range names {
		word := leadWord(name)
		if _, ok := groups[word]; !ok {
			order = append(order, word)
		}

		groups[word] = append(groups[word], name)
	}

	out := make([][]string, 0, len(order))
	for _, word := range order {
		out = append(out, groups[word])
	}

	return out
}

func leadWord(name string) string {
	for i, r := range name {
		if i > 0 && r >= 'A' && r <= 'Z' {
			return strings.ToLower(name[:i])
		}
	}

	return strings.ToLower(name)
}

func hasBypass(gen *ast.GenDecl) bool {
	if gen.Doc == nil {
		return false
	}

	for _, c := range gen.Doc.List {
		if strings.HasPrefix(c.Text, bypass) && strings.TrimSpace(strings.TrimPrefix(c.Text, bypass)) != "" {
			return true
		}
	}

	return false
}

func readBaseline() map[string]bool {
	out := map[string]bool{}

	f, err := os.Open(baselinePath)
	if err != nil {
		return out
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if line := strings.TrimSpace(sc.Text()); line != "" {
			out[line] = true
		}
	}

	return out
}
