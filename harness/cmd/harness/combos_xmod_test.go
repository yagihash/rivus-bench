package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// -set combos-xmod (G17) does nothing, and passes, while combos/<lang>/xmod does not exist or has no fixture: the CI jobs may run
// before the first fixture. It never makes the tree.
func TestComboXmodSetEmptyTree(t *testing.T) { testSetEmptyTree(t, "xmod") }

// -set combos-async (G18) is the same.
func TestComboAsyncSetEmptyTree(t *testing.T) { testSetEmptyTree(t, "async") }

func testSetEmptyTree(t *testing.T, tree string) {
	for _, lang := range []string{"go", "dart", "rust"} {
		root := t.TempDir()
		for _, cmd := range []string{"take-truth", "check-grammar"} {
			if code, msg := runArgs(t, cmd, "-lang", lang, "-set", "combos-"+tree, "-root", root); code != 0 {
				t.Fatalf("%s %s with no tree: code %d: %s", cmd, lang, code, msg)
			}
		}
		if _, err := os.Stat(filepath.Join(root, "combos")); err == nil {
			t.Errorf("%s: combos/ was made", lang)
		}
		if err := os.MkdirAll(filepath.Join(root, "combos", lang, tree, "fixtures"), 0o755); err != nil {
			t.Fatal(err)
		}
		for _, cmd := range []string{"take-truth", "check-grammar"} {
			if code, msg := runArgs(t, cmd, "-lang", lang, "-set", "combos-"+tree, "-root", root); code != 0 {
				t.Fatalf("%s %s with an empty tree: code %d: %s", cmd, lang, code, msg)
			}
		}
		if files, _ := filepath.Glob(filepath.Join(root, "combos", lang, tree, "truth", "*")); len(files) != 0 {
			t.Errorf("%s: truth files from no fixture: %v", lang, files)
		}
	}
	if code, msg := runArgs(t, "take-truth", "-lang", "go", "-set", "combos-"+tree, "-root", t.TempDir(), "-no-todo"); code != 2 {
		t.Errorf("-no-todo is not for -set: code %d: %s", code, msg)
	}
}

// The committed meta of combos/dart/xmod records the modules and the join form.
func TestDartXmodMeta(t *testing.T) {
	b, err := os.ReadFile("../../../combos/dart/xmod/_meta.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{`"modules":2`, `"join":"path-dep"`, `"contexts":["xmod","xmod-deep","xmod-method"]`} {
		if !strings.Contains(string(b), w) {
			t.Errorf("_meta.json lacks %s: %s", w, b)
		}
	}
}
