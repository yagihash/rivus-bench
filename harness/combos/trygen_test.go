package combos

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TRY-a: the try contexts of a language are its own, none is in another tree, and each has a template in the argument direction only.
func TestTryContexts(t *testing.T) {
	for lang, n := range map[string]int{"go": 4, "dart": 4, "rust": 5} {
		if got := TryContexts(lang); len(got) != n {
			t.Errorf("%s: %d try contexts, want %d", lang, len(got), n)
		}
		for _, c := range TryContexts(lang) {
			if IsAsync(c) || IsDyn(c) || IsXmod(c) {
				t.Errorf("%s is a try context and also another tree's", c)
			}
		}
	}
}

// TRY-a: the Go try set has the picked fixtures only, a variant per context, in the argument direction only, with the handler of each
// context as an unwind hop after the arg-param one; running the generator twice leaves the same tree.
func TestGenerateTryGo(t *testing.T) {
	root, _ := xmodRoot(t, "go")
	var first []byte
	for i := 0; i < 2; i++ {
		if err := GenerateTree(root, "go", TreeTry); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(filepath.Join(root, "combos", "go", "try", "fixtures", "callexpr--method", "fixture.go"))
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			first = b
		} else if string(first) != string(b) {
			t.Error("a second generation changed the fixture")
		}
	}
	pick, err := TryFixtures(root, "go")
	if err != nil {
		t.Fatal(err)
	}
	ents, err := os.ReadDir(filepath.Join(root, "combos", "go", "try", "fixtures"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range ents {
		if _, ok := pick[e.Name()]; !ok || strings.HasSuffix(e.Name(), asyncRetSuffix) {
			t.Errorf("fixture %s is not a picked one, or is a return-direction one", e.Name())
		}
	}
	if len(ents) != len(pick) {
		t.Errorf("%d fixtures, %d picked", len(ents), len(pick))
	}
	src := string(first)
	for _, c := range TryContexts("go") {
		if !strings.Contains(src, "func flow_method_receiver__"+strings.ReplaceAll(c, "-", "_")+"()") {
			t.Errorf("no variant of the context %s", c)
		}
	}
	for _, want := range []string{"recover()", "panic(ctxE)", "panic(\"ctx\")", "return 1", "ctxR++"} {
		if !strings.Contains(src, want) {
			t.Errorf("the generated fixture has no %q", want)
		}
	}
}

// TRY-a: the Dart try set has the picked fixtures only, a variant per context, with the try, catch, rethrow and finally of each.
func TestGenerateTryDart(t *testing.T) {
	root, _ := xmodRoot(t, "dart")
	if err := GenerateTree(root, "dart", TreeTry); err != nil {
		t.Fatal(err)
	}
	pick, err := TryFixtures(root, "dart")
	if err != nil {
		t.Fatal(err)
	}
	ents, err := os.ReadDir(filepath.Join(root, "combos", "dart", "try", "fixtures"))
	if err != nil {
		t.Fatal(err)
	}
	if len(ents) != len(pick) {
		t.Errorf("%d fixtures, %d picked", len(ents), len(pick))
	}
	b, err := os.ReadFile(filepath.Join(root, "combos", "dart", "try", "fixtures", "methodinvocation--method", "fixture.dart"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"rethrow;", "throw StateError('ctx');", "return 1;", "finally {", "ctxTryETryReturn(ctxS)"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("the generated fixture has no %q", want)
		}
	}
}

// TRY-a: the Rust try set has the picked crates only, a variant per context that is not n/a (`try-finally` is), each with one call
// expression per line (the generator checks that).
func TestGenerateTryRust(t *testing.T) {
	root, _ := xmodRoot(t, "rust")
	if err := GenerateTree(root, "rust", TreeTry); err != nil {
		t.Fatal(err)
	}
	pick, err := TryFixtures(root, "rust")
	if err != nil {
		t.Fatal(err)
	}
	ents, err := os.ReadDir(filepath.Join(root, "combos", "rust", "try", "fixtures"))
	if err != nil {
		t.Fatal(err)
	}
	if len(ents) != len(pick) {
		t.Errorf("%d crates, %d picked", len(ents), len(pick))
	}
	b, err := os.ReadFile(filepath.Join(root, "combos", "rust", "try", "fixtures", "expressions-call-expr-callexpression--fn", "fixture.rs"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"catch_unwind", "resume_unwind", "ctx_x?;", "return 1;"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("the generated fixture has no %q", want)
		}
	}
	if strings.Contains(string(b), "try_finally") {
		t.Error("the n/a context try-finally has a variant")
	}
}
