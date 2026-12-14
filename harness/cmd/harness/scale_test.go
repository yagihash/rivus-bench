package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScaleCLIRefusals(t *testing.T) {
	foreign := t.TempDir()
	os.WriteFile(filepath.Join(foreign, "mine.txt"), []byte("x"), 0o644)
	root := filepath.Join("..", "..", "..")
	for _, c := range []struct {
		name string
		cmd  string
		args []string
		code int
		want string
	}{
		{"unknown shape", "gen-scale", []string{"-lang", "go", "-shape", "zigzag", "-n", "5", "-out", t.TempDir()}, 2, "unknown shape"},
		{"n below 3", "gen-scale", []string{"-lang", "go", "-shape", "chain", "-n", "2", "-out", t.TempDir()}, 2, "-n 2"},
		{"no out", "gen-scale", []string{"-lang", "go", "-shape", "chain", "-n", "5"}, 2, "-out is required"},
		{"foreign out", "gen-scale", []string{"-lang", "rust", "-shape", "chain", "-n", "5", "-root", root, "-out", foreign}, 1, "refusing to write"},
		{"committed, lang not implemented", "gen-scale", []string{"-committed", "-lang", "cobol"}, 1, "not implemented yet"},
		{"check, lang not implemented", "check-scale", []string{"-lang", "cobol"}, 1, "not implemented yet"},
		{"check without lang or dir", "check-scale", nil, 2, "-lang or -dir"},
		{"only matches nothing", "check-scale", []string{"-lang", "go", "-only", "nest", "-root", root}, 1, "matches no committed go program"},
		{"only malformed glob", "check-scale", []string{"-lang", "go", "-only", "perf/[", "-root", root}, 2, "syntax error in pattern"},
		{"only empty glob", "check-scale", []string{"-lang", "go", "-only", "perf/go/nest/n3,", "-root", root}, 2, "empty glob"},
		{"check -dir without meta", "check-scale", []string{"-dir", t.TempDir()}, 1, "meta.json"},
	} {
		var out, errb bytes.Buffer
		if code := runScale(c.cmd, c.args, &out, &errb); code != c.code || !strings.Contains(errb.String(), c.want) {
			t.Errorf("%s: exit %d, stderr %q; want exit %d with %q", c.name, code, errb.String(), c.code, c.want)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(foreign, "mine.txt")); string(b) != "x" {
		t.Error("foreign file touched")
	}
}
