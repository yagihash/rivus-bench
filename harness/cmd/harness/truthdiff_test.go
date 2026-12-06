package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func runTD(args ...string) (int, string, string) {
	var o, e bytes.Buffer
	c := runTruthDiff(args, &o, &e)
	return c, o.String(), e.String()
}

func TestTruthDiffRefusals(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	for _, c := range []struct {
		name string
		args []string
		code int
		want string
	}{
		{"no old", []string{"-new", "WORKTREE"}, 2, "-old and -new"},
		{"unknown ref", []string{"-old", "no-such-ref-xyz", "-new", "WORKTREE", "-root", root}, 2, "unknown ref"},
		{"unknown kind", []string{"-old", "WORKTREE", "-new", "WORKTREE", "-kinds", "nope"}, 2, "unknown kind"},
		{"bad format", []string{"-old", "WORKTREE", "-new", "WORKTREE", "-format", "xml"}, 2, "-format"},
		{"md", []string{"-old", "WORKTREE", "-new", "WORKTREE", "-format", "md"}, 1, "not implemented yet"},
		{"digest", []string{"-digest", "-new", "WORKTREE"}, 1, "not implemented yet"},
	} {
		code, _, stderr := runTD(c.args...)
		if code != c.code || !strings.Contains(stderr, c.want) {
			t.Errorf("%s: exit %d (want %d), stderr %q (want %q)", c.name, code, c.code, stderr, c.want)
		}
	}
}
