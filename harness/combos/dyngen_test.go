package combos

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// G22: the dyn contexts are the contexts of a language that no other language has; the others are n/a with a reason of the language, and
// no context is both async and dyn.
func TestDynContexts(t *testing.T) {
	want := map[string]int{"go": 3, "dart": 3, "rust": 1}
	for lang, n := range want {
		if got := DynContexts(lang); len(got) != n {
			t.Errorf("%s: %d dyn contexts, want %d", lang, len(got), n)
		}
		for _, c := range DynContexts(lang) {
			if IsAsync(c) || IsXmod(c) {
				t.Errorf("%s is a dyn context and also another tree's", c)
			}
		}
		for _, c := range Contexts(lang) {
			if IsDyn(c.Name) && (c.NA == "") != containsStr(DynContexts(lang), c.Name) {
				t.Errorf("%s: context %s has n/a %q", lang, c.Name, c.NA)
			}
		}
	}
	if _, err := LoadTreeTemplate("", "go", TreeDyn, "go", false); err == nil {
		t.Error("`go` is an async context of Go, but LoadTreeTemplate loaded it from the dyn tree")
	}
}

// G22: the dyn generator has no language but Go yet, and running it twice leaves the same tree.
func TestGenerateTreeDyn(t *testing.T) {
	root, _ := xmodRoot(t, "go")
	var first []byte
	for i := 0; i < 2; i++ {
		if err := GenerateTree(root, "go", TreeDyn); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(filepath.Join(root, "combos", "go", "dyn", "fixtures", "ifstmt--if", "fixture.go"))
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			first = b
		} else if string(first) != string(b) {
			t.Error("a second generation changed the fixture")
		}
	}
	for _, lang := range []string{"dart", "rust"} {
		if err := GenerateTree(root, lang, TreeDyn); err == nil {
			t.Errorf("there is no dyn generator for %s yet, but GenerateTree did not fail", lang)
		}
	}
}

func containsStr(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

// G22: the Go dyn set has one fixture per fixture of the base set whose pkg cell is not n/a (and one --ret next to it), with a variant per
// context; each dynamic call is on a line of its own and is the arg-param hop; the function names have no hyphen.
func TestGenerateDynGo(t *testing.T) {
	root, _ := xmodRoot(t, "go")
	if err := GenerateTree(root, "go", TreeDyn); err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(root, "combos", "go", "dyn", "fixtures")
	if _, err := os.Stat(filepath.Join(base, "valuespec--package-call")); err == nil {
		t.Error("valuespec--package-call has a pkg n/a cell, so it has no dyn fixture")
	}
	for dir, wants := range map[string][]string{
		"ifstmt--if":      {"__reflect_call()", "__reflect_method()", "__reflect_index()", `ctxT.MethodByName("M")`, "ctxT.Method(0)", "ctxF.Call(ctxA)"},
		"ifstmt--if--ret": {"ctxF.Call(ctxA)[0]", "ctxV.Interface().(int)", "sink(ctxR)"},
	} {
		src, err := os.ReadFile(filepath.Join(base, dir, "fixture.go"))
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range wants {
			if !strings.Contains(string(src), want) {
				t.Errorf("%s/fixture.go has no %s", dir, want)
			}
		}
	}
}
