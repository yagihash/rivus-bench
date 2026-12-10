package combos

import (
	"os"
	"path/filepath"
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

// G22: gen-combos -dir dyn writes nothing for Go while there is no template under templates/go/combos/dyn, and has no generator for the other
// languages yet; running it twice leaves the same tree.
func TestGenerateTreeDyn(t *testing.T) {
	root, _ := xmodRoot(t, "go")
	for i := 0; i < 2; i++ {
		if err := GenerateTree(root, "go", TreeDyn); err != nil {
			t.Fatal(err)
		}
	}
	if ents, err := os.ReadDir(filepath.Join(root, "combos", "go", "dyn", "fixtures")); err == nil && len(ents) > 0 {
		t.Errorf("fixtures without a template: %v", ents)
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
