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
	want := map[string]int{"go": 3, "dart": 3, "rust": 2}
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

// G22: running the dyn generator twice leaves the same tree.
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

// G22: the Dart dyn set has a fixture and a --ret one per fixture of the base set whose pkg cell is not n/a; the dynamic call is on the line of
// its own with the arg-param hop, it is awaited, and generating twice leaves the same tree.
func TestGenerateDynDart(t *testing.T) {
	root, _ := xmodRoot(t, "dart")
	var first []byte
	for i := 0; i < 2; i++ {
		if err := GenerateTree(root, "dart", TreeDyn); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(filepath.Join(root, "combos", "dart", "dyn", "fixtures", "argumentlist", "fixture.dart"))
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			first = b
		} else if string(first) != string(b) {
			t.Error("a second generation changed the fixture")
		}
	}
	for dir, wants := range map[string][]string{
		"argumentlist":      {"dynamic ctxD = CtxDynE();", "await ctxD.m(ctxS);", "dynamic ctxF = ctxDynFnE;", "await ctxF(ctxS);"},
		"argumentlist--ret": {"final int ctxR = await ctxD.m(ctxS);", "final int ctxR = await ctxF(ctxS);", "sink(ctxR);"},
	} {
		src, err := os.ReadFile(filepath.Join(root, "combos", "dart", "dyn", "fixtures", dir, "fixture.dart"))
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range wants {
			if !strings.Contains(string(src), want) {
				t.Errorf("%s/fixture.dart has no %s", dir, want)
			}
		}
	}
}

// G22: the Rust dyn set has a crate and a --ret one per fixture whose pkg cell is not n/a; the closure is called through a downcast reference
// on a line of its own with the arg-param hop, and the function names carry no hyphen of the context.
func TestGenerateDynRust(t *testing.T) {
	root, _ := xmodRoot(t, "rust")
	var first []byte
	for i := 0; i < 2; i++ {
		if err := GenerateTree(root, "rust", TreeDyn); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(filepath.Join(root, "combos", "rust", "dyn", "fixtures", "vec", "fixture.rs"))
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			first = b
		} else if string(first) != string(b) {
			t.Error("a second generation changed the fixture")
		}
	}
	for dir, wants := range map[string][]string{
		"vec":      {"pub fn flow_vec_clone_any_downcast()", ".downcast_ref::<CtxFne>()", "ctx_f(ctx_s);", "pub fn flow_vec_clone_any_method()", ".downcast::<CtxObjE>()", "ctx_o.run(ctx_s);"},
		"vec--ret": {"let ctx_r = ctx_f(ctx_s);", "sink(ctx_r);"},
	} {
		src, err := os.ReadFile(filepath.Join(root, "combos", "rust", "dyn", "fixtures", dir, "fixture.rs"))
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range wants {
			if !strings.Contains(string(src), want) {
				t.Errorf("%s/fixture.rs has no %s", dir, want)
			}
		}
	}
}
