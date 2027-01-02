package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// gen-library writes nothing while no cell is delivered, refuses a language it does not generate, and fails on a table that no cell uses.
func TestGenLibrary(t *testing.T) {
	root := t.TempDir()
	if code, msg := runArgs(t, "gen-library", "-lang", "go", "-root", root); code != 0 {
		t.Fatalf("no table: code %d: %s", code, msg)
	}
	if _, err := os.Stat(filepath.Join(root, "library")); err == nil {
		t.Error("library/ was made with no table")
	}
	if code, _ := runArgs(t, "gen-library", "-lang", "dart", "-root", root); code != 2 {
		t.Errorf("a language with no generator: code %d", code)
	}
	dir := filepath.Join(root, "templates", "go", "library")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ctor.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, msg := runArgs(t, "gen-library", "-lang", "go", "-root", root); code != 1 {
		t.Errorf("a table no cell uses: code %d: %s", code, msg)
	}
}

// take-truth -set library does nothing while there is no library/<lang>, check-grammar -set library passes on no tree, and a language or a
// flag that the set does not take is refused.
func TestLibrarySetNoTree(t *testing.T) {
	root := t.TempDir()
	for _, cmd := range []string{"take-truth", "check-grammar"} {
		if code, msg := runArgs(t, cmd, "-lang", "go", "-set", "library", "-root", root); code != 0 {
			t.Fatalf("%s: code %d: %s", cmd, code, msg)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "library")); err == nil {
		t.Error("library/ was made")
	}
	if code, msg := runArgs(t, "take-truth", "-lang", "go", "-set", "library", "-root", root, "-verify-inputs"); code != 2 || !strings.Contains(msg, "-set library") {
		t.Errorf("a flag the set does not take: code %d: %s", code, msg)
	}
	if code, _ := runArgs(t, "take-truth", "-lang", "dart", "-set", "library", "-root", root); code != 2 {
		t.Errorf("a language with no take: code %d", code)
	}
}
