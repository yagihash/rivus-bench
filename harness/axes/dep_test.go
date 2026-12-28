package axes

import (
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// In every pair of variants x and x-own of the dep axis, the flow and control lines differ in nothing but the names by which the code
// of the dependency and its copy in the fixture are reached; and the decls of x-own are the declarations of the package x imports.
func TestDepOwnLinesAreTheTwins(t *testing.T) {
	tables, err := Load(TablesDir(filepath.Join("..", ".."), "go"))
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]Variant{}
	for _, v := range tables["dep"].Variants {
		byName[v.Name] = v
	}
	own := strings.NewReplacer("flight.Group", "Group{N}", "lane.Run{N}", "Run{N}")
	rename := func(lines []string) []string {
		out := make([]string, len(lines))
		for i, l := range lines {
			out[i] = own.Replace(l)
		}
		return out
	}
	pairs := 0
	for _, name := range depVariants() {
		if strings.HasSuffix(name, "-own") {
			continue
		}
		pairs++
		dep, ok1 := byName[name]
		copied, ok2 := byName[name+"-own"]
		if !ok1 || !ok2 {
			t.Errorf("%s or %s-own is missing", name, name)
			continue
		}
		if !slices.Equal(rename(dep.Flow), copied.Flow) || !slices.Equal(rename(dep.Ctrl), copied.Ctrl) {
			t.Errorf("%s and %s-own differ in more than the names", name, name)
		}
		if len(dep.Imports) != 1 {
			t.Errorf("%s imports %v, not one package of the dependency", name, dep.Imports)
			continue
		}
		module := moduleDecls(t, dep.Imports[0])
		if decls := copiedDecls(t, copied, tables["dep"].PairTypes()); !slices.Equal(module, decls) {
			t.Errorf("%s-own differs from %s:\nthe module:\n%s\nthe decls:\n%s", name, dep.Imports[0], strings.Join(module, "\n"), strings.Join(decls, "\n"))
		}
	}
	if pairs == 0 {
		t.Error("no pair was compared")
	}
}

// moduleDecls are the declarations of the package pkg of the dependency of the axis dep, as the committed module cache has it.
func moduleDecls(t *testing.T, pkg string) []string {
	t.Helper()
	d, ok := goDepOf("dep")
	if !ok {
		t.Fatal("the axis dep has no dependency")
	}
	sub, ok := strings.CutPrefix(pkg, d.module+"/")
	if !ok {
		t.Fatalf("%s is not a package of %s", pkg, d.module)
	}
	files, err := filepath.Glob(filepath.Join(d.dir(filepath.Join("..", "..")), filepath.FromSlash(sub), "*.go"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no source of %s: %v", pkg, err)
	}
	var out []string
	for _, f := range files {
		out = append(out, printedDecls(t, f, nil)...)
	}
	return out
}

// copiedDecls are the declarations of the variant v with the names of the module: a copy that uses {T} is one function for each
// type, named for it as the module's are (RunInt), and any other is filled once, with no type in its names.
func copiedDecls(t *testing.T, v Variant, types []string) []string {
	t.Helper()
	slots := []TypeSlots{{}}
	if strings.Contains(strings.Join(v.Decls, "\n"), "{T}") {
		slots = slots[:0]
		for _, typ := range types {
			slots = append(slots, langs["go"].types[typ])
		}
	}
	var out []string
	for _, s := range slots {
		out = append(out, printedDecls(t, v.Name, "package own\n"+strings.Join(fill(v.Decls, s), "\n"))...)
	}
	return out
}

// printedDecls are the declarations of a Go file but its imports, each parsed without comments and printed without the positions of
// the source, so that the layout of neither side counts. src is as for parser.ParseFile.
func printedDecls(t *testing.T, name string, src any) []string {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), name, src, 0)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, decl := range f.Decls {
		if g, ok := decl.(*ast.GenDecl); ok && g.Tok == token.IMPORT {
			continue
		}
		var b strings.Builder
		if err := printer.Fprint(&b, token.NewFileSet(), decl); err != nil {
			t.Fatal(err)
		}
		out = append(out, b.String())
	}
	return out
}
