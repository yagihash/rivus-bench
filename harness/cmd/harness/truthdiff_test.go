package main

import (
	"bytes"
	"os"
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
		{"duplicate kind", []string{"-old", "WORKTREE", "-new", "WORKTREE", "-kinds", "flow,flow"}, 2, "twice"},
		{"unknown lang", []string{"-old", "WORKTREE", "-new", "WORKTREE", "-lang", "ruby"}, 2, "unknown language"},
		{"bad format", []string{"-old", "WORKTREE", "-new", "WORKTREE", "-format", "xml"}, 2, "-format"},
		{"digest with old", []string{"-digest", "-new", "WORKTREE", "-old", "WORKTREE"}, 2, "-digest cannot be combined with -old"},
		{"digest with check-keys", []string{"-digest", "-new", "WORKTREE", "-check-keys"}, 2, "-digest cannot be combined with -check-keys"},
		{"digest with allow", []string{"-digest", "-new", "WORKTREE", "-allow", "x.json"}, 2, "-digest cannot be combined with -allow"},
		{"max-bytes with json", []string{"-old", "WORKTREE", "-new", "WORKTREE", "-format", "json", "-max-bytes", "100"}, 2, "need -format md"},
		{"trim-note with json", []string{"-old", "WORKTREE", "-new", "WORKTREE", "-format", "json", "-trim-note", "x"}, 2, "need -format md"},
		{"digest without new", []string{"-digest"}, 2, "-digest needs -new"},
	} {
		code, _, stderr := runTD(c.args...)
		if code != c.code || !strings.Contains(stderr, c.want) {
			t.Errorf("%s: exit %d (want %d), stderr %q (want %q)", c.name, code, c.code, stderr, c.want)
		}
	}
}

func TestTruthDiffDigest(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	code, out, stderr := runTD("-digest", "-new", "WORKTREE", "-kinds", "flow", "-root", root)
	if code != 0 || !strings.HasPrefix(out, "Digests of WORKTREE:") {
		t.Errorf("md: exit %d, stdout %q, stderr %q", code, out, stderr)
	}
	code, out, stderr = runTD("-digest", "-new", "WORKTREE", "-kinds", "flow", "-format", "json", "-root", root)
	if code != 0 || !strings.Contains(out, `"digests"`) {
		t.Errorf("json: exit %d, stdout %q, stderr %q", code, out, stderr)
	}
}

func TestTruthDiffMarkdownEmpty(t *testing.T) {
	code, out, stderr := runTD("-old", "WORKTREE", "-new", "WORKTREE", "-format", "md", "-lang", "go", "-kinds", "flow", "-root", filepath.Join("..", "..", ".."))
	if code != 0 || out != "no truth change\n" {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out, stderr)
	}
}

// Two work trees need no git: a directory that is not a repository works.
func TestTruthDiffWorktreeOutsideGit(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "truth", "go"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "truth", "go", "_meta.json"), []byte(`{"lang":"go","toolchain":"go1","lang_version":"go1","schema":1}`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, stderr := runTD("-old", "WORKTREE", "-new", "WORKTREE", "-root", dir, "-lang", "go", "-kinds", "flow")
	if code != 0 || !strings.Contains(out, `"lang": [`) || !strings.Contains(out, `"go"`) {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out, stderr)
	}
}

func TestTruthDiffLangHeader(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	code, out, e := runTD("-old", "WORKTREE", "-new", "WORKTREE", "-root", root, "-lang", "go", "-kinds", "flow")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, e)
	}
	if !strings.Contains(out, `"go":`) || strings.Contains(out, `"dart":`) || strings.Contains(out, `"rust":`) {
		t.Errorf("toolchains of -lang go:\n%s", out)
	}
}

func TestTruthDiffCheckReasons(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	if code, _, stderr := runTD("-check-reasons", "-digest", "-new", "WORKTREE", "-root", root); code != 2 || !strings.Contains(stderr, "-check-reasons") {
		t.Errorf("combined with -digest: exit %d, stderr %q", code, stderr)
	}
	// Two work trees have no change: nothing is unknown.
	if code, out, stderr := runTD("-check-reasons", "-old", "WORKTREE", "-new", "WORKTREE", "-root", root); code != 0 || out != "" {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out, stderr)
	}
}
