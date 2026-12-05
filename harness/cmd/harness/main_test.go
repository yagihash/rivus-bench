package main

import (
	"os"
	"strings"
	"testing"
)

// runArgs runs the command with files for its output and returns its exit code and what it wrote to stderr.
func runArgs(t *testing.T, args ...string) (int, string) {
	t.Helper()
	out, err := os.CreateTemp(t.TempDir(), "out")
	if err != nil {
		t.Fatal(err)
	}
	errf, err := os.CreateTemp(t.TempDir(), "err")
	if err != nil {
		t.Fatal(err)
	}
	code := run(args, out, errf)
	b, _ := os.ReadFile(errf.Name())
	return code, string(b)
}

// TestTakeTruthFlags: the flags of the input index are for Rust only, and -verify-inputs takes no other selection.
func TestTakeTruthFlags(t *testing.T) {
	for _, args := range [][]string{
		{"take-truth", "-lang", "go", "-verify-inputs"},
		{"take-truth", "-lang", "dart", "-skip-unchanged"},
		{"take-truth", "-lang", "rust", "-verify-inputs", "-only", "assert"},
		{"take-truth", "-lang", "rust", "-verify-inputs", "-skip-unchanged"},
		{"take-truth", "-lang", "rust", "-only", ","},
	} {
		if code, msg := runArgs(t, args...); code != 2 || !strings.Contains(msg, "take-truth:") {
			t.Errorf("%v: code %d, %q", args, code, msg)
		}
	}
}
