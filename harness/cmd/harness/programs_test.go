package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// take-truth -set programs does nothing while there is no programs/go (the CI step may run before the first program), and is for Go, Dart and Rust.
func TestTakeProgramsNoTree(t *testing.T) {
	root := t.TempDir()
	for _, lang := range []string{"go", "dart", "rust"} {
		if code, msg := runArgs(t, "take-truth", "-lang", lang, "-set", "programs", "-root", root); code != 0 {
			t.Fatalf("%s: code %d: %s", lang, code, msg)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "programs")); err == nil {
		t.Error("programs/ was made")
	}
	if code, msg := runArgs(t, "take-truth", "-lang", "rust", "-set", "programs", "-root", root, "-verify-inputs"); code != 2 || !strings.Contains(msg, "-set programs") {
		t.Errorf("rust with a flag that programs do not take: code %d: %s", code, msg)
	}
}
