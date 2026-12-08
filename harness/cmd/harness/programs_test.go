package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// take-truth -set programs does nothing while there is no programs/go (the CI step may run before the first program), and is for Go and Dart.
func TestTakeProgramsNoTree(t *testing.T) {
	root := t.TempDir()
	if code, msg := runArgs(t, "take-truth", "-lang", "go", "-set", "programs", "-root", root); code != 0 {
		t.Fatalf("code %d: %s", code, msg)
	}
	if _, err := os.Stat(filepath.Join(root, "programs")); err == nil {
		t.Error("programs/ was made")
	}
	if code, msg := runArgs(t, "take-truth", "-lang", "rust", "-set", "programs", "-root", root); code != 2 || !strings.Contains(msg, "-set programs") {
		t.Errorf("rust: code %d: %s", code, msg)
	}
}
