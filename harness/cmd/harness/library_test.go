package main

import (
	"os"
	"path/filepath"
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
