// Command gencards writes the card sets shipped with goFlash: the math tables
// and one set per Go standard library package, generated from GOROOT source.
//
//	go run ./cmd/gencards -goroot "$(go env GOROOT)" -out cards
package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/build"
	"go/doc"
	"go/parser"
	"go/printer"
	"go/token"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type card struct {
	Front string `json:"front"`
	Back  string `json:"back"`
}

type set struct {
	Title string `json:"title"`
	Cards []card `json:"cards"`
}

type group struct {
	Title string   `json:"title"`
	Sets  []string `json:"sets"`
}

func main() {
	goroot := flag.String("goroot", "", "Go root to read the standard library from")
	out := flag.String("out", "cards", "cards folder to write")
	flag.Parse()
	if *goroot == "" {
		log.Fatal("-goroot is required")
	}
	if err := writeMath(*out); err != nil {
		log.Fatal(err)
	}
	if err := writeStdlib(*goroot, *out); err != nil {
		log.Fatal(err)
	}
}

func writeJSON(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil { // #nosec G301 -- cards are public data shipped in the release zip
		return err
	}
	data, err := json.Marshal(v, jsontext.WithIndent("  "))
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644) // #nosec G306 -- cards are public data shipped in the release zip
}

func writeMath(out string) error {
	var add, sub, mul, div []card
	for a := 0; a <= 12; a++ {
		for b := 0; b <= 12; b++ {
			add = append(add, card{fmt.Sprintf("%d + %d", a, b), fmt.Sprint(a + b)})
			mul = append(mul, card{fmt.Sprintf("%d × %d", a, b), fmt.Sprint(a * b)})
			if a >= b {
				sub = append(sub, card{fmt.Sprintf("%d - %d", a, b), fmt.Sprint(a - b)})
			}
			if b > 0 {
				div = append(div, card{fmt.Sprintf("%d ÷ %d", a*b, b), fmt.Sprint(a)})
			}
		}
	}
	sets := []struct {
		file string
		set  set
	}{
		{"addition.json", set{"Addition", add}},
		{"subtraction.json", set{"Subtraction", sub}},
		{"multiplication.json", set{"Multiplication", mul}},
		{"division.json", set{"Division", div}},
	}
	links := make([]string, 0, len(sets))
	for _, s := range sets {
		if err := writeJSON(filepath.Join(out, "math", s.file), s.set); err != nil {
			return err
		}
		links = append(links, "math/"+s.file)
	}
	return writeJSON(filepath.Join(out, "math.json"), group{"Math", links})
}

// writeStdlib writes one set per top-level path element, so crypto and every
// crypto/... package share one set. Card fronts keep the full import path.
func writeStdlib(goroot, out string) error {
	src := filepath.Join(goroot, "src")
	var tops []string
	byTop := map[string][]card{}
	err := filepath.WalkDir(src, func(dir string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(src, dir) // dir is always under src
		importPath := filepath.ToSlash(rel)
		if skip(importPath) {
			return filepath.SkipDir
		}
		cards, err := packageCards(dir, importPath)
		if err != nil || len(cards) == 0 {
			return err
		}
		top, _, _ := strings.Cut(importPath, "/")
		if _, seen := byTop[top]; !seen {
			tops = append(tops, top)
		}
		byTop[top] = append(byTop[top], cards...)
		return nil
	})
	if err != nil {
		return err
	}
	links := make([]string, 0, len(tops))
	for _, top := range tops {
		file := top + ".json"
		links = append(links, "go-stdlib/"+file)
		if err := writeJSON(filepath.Join(out, "go-stdlib", file), set{top, byTop[top]}); err != nil {
			return err
		}
	}
	return writeJSON(filepath.Join(out, "go-stdlib.json"), group{"Go Standard Library", links})
}

func skip(importPath string) bool {
	if importPath == "." {
		return false
	}
	first, _, _ := strings.Cut(importPath, "/")
	switch first {
	case "cmd", "vendor", "syscall", "builtin":
		return true
	}
	for part := range strings.SplitSeq(importPath, "/") {
		if part == "internal" || part == "testdata" || strings.HasPrefix(part, "_") || strings.HasPrefix(part, ".") {
			return true
		}
	}
	return false
}

func packageCards(dir, importPath string) ([]card, error) {
	ctx := build.Default
	ctx.GOOS, ctx.GOARCH, ctx.CgoEnabled = "linux", "amd64", true
	pkg, err := ctx.ImportDir(dir, 0)
	if err != nil {
		if _, ok := errors.AsType[*build.NoGoError](err); ok {
			return nil, nil
		}
		return nil, fmt.Errorf("%s: %w", importPath, err)
	}
	if pkg.Name == "main" {
		return nil, nil
	}
	fset := token.NewFileSet()
	files := make([]*ast.File, 0, len(pkg.GoFiles)+len(pkg.CgoFiles))
	for _, name := range slices.Concat(pkg.GoFiles, pkg.CgoFiles) {
		f, parseErr := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.ParseComments)
		if parseErr != nil {
			return nil, parseErr
		}
		files = append(files, f)
	}
	p, err := doc.NewFromFiles(fset, files, importPath)
	if err != nil {
		return nil, err
	}
	return funcCards(fset, p, importPath), nil
}

func funcCards(fset *token.FileSet, p *doc.Package, importPath string) []card {
	funcs := slices.Clone(p.Funcs)
	for _, t := range p.Types {
		funcs = append(funcs, t.Funcs...)
	}
	slices.SortFunc(funcs, func(a, b *doc.Func) int { return strings.Compare(a.Name, b.Name) })
	cards := make([]card, 0, len(funcs))
	for _, f := range funcs {
		if !ast.IsExported(f.Name) {
			continue
		}
		summary := p.Synopsis(f.Doc)
		if summary == "" {
			summary = "(no doc comment)"
		}
		back := signature(fset, f.Decl) + "\n\n" + summary
		cards = append(cards, card{importPath + "." + f.Name, back})
	}
	return cards
}

func signature(fset *token.FileSet, decl *ast.FuncDecl) string {
	d := *decl
	d.Body, d.Doc = nil, nil
	var b strings.Builder
	cfg := printer.Config{Mode: printer.UseSpaces, Tabwidth: 4}
	if err := cfg.Fprint(&b, fset, &d); err != nil {
		return "func " + decl.Name.Name
	}
	return b.String()
}
