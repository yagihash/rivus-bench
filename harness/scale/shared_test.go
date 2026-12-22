package scale

// Helpers that the tests of more than one language call. This file has no language in its name so that a change here runs every
// CI job (the path filters of .github/workflows/ci.yml).

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// checkAt checks that file:line:col points at tok.
func checkAt(t *testing.T, files map[string]string, at, tok string) {
	t.Helper()
	p := strings.Split(at, ":")
	if len(p) != 3 {
		t.Fatalf("position %q", at)
	}
	var line, col int
	if _, err := fmt.Sscan(p[1], &line); err != nil {
		t.Fatal(err)
	}
	if _, err := fmt.Sscan(p[2], &col); err != nil {
		t.Fatal(err)
	}
	l := strings.Split(files[p[0]], "\n")
	if line < 1 || line > len(l) || col < 1 || !strings.HasPrefix(l[line-1][col-1:], tok) {
		t.Errorf("%s does not point at %s", at, tok)
	}
}

func wrapProgram(t *testing.T, n int, k KnobSet) Program {
	t.Helper()
	return wrapArgProgram(t, n, k, "")
}

func wrapArgProgram(t *testing.T, n int, k KnobSet, arg string) Program {
	t.Helper()
	p, err := GenerateChecked(Options{Lang: "go", Shape: "wrap", N: n, Knobs: k, WrapArg: arg, PerFile: 5, Root: repoRoot(t)})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func checkWrapWideRebuildFilled(t *testing.T, lang, tool string) {
	t.Helper()
	if _, err := exec.LookPath(tool); err != nil {
		t.Skipf("%s is not on PATH", tool)
	}
	p, err := GenerateChecked(Options{Lang: lang, Shape: "wrap", WrapArg: "wide", N: 3,
		Knobs: KnobSet{"rebuild": 1, "filled": 2}, Root: repoRoot(t)})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := WriteDir(dir, p); err != nil {
		t.Fatal(err)
	}
	if err := CheckDir(dir); err != nil {
		t.Error(err)
	}
}

// sameWideCounts checks that another language's program has the counts of the Go one; files and lines differ by language.
func sameWideCounts(t *testing.T, got, goProg Program) {
	t.Helper()
	g, w := got.Meta.Counts, goProg.Meta.Counts
	g.Files, g.Lines, w.Files, w.Lines = 0, 0, 0, 0
	if g != w {
		t.Errorf("counts: %+v, go %+v", g, w)
	}
}

func wideProgram(t *testing.T, n int, k KnobSet) Program {
	t.Helper()
	p, err := GenerateChecked(Options{Lang: "go", Shape: "wide", N: n, Knobs: k, PerFile: 5, Root: repoRoot(t)})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func dartShape(t *testing.T, shape string, o Options) Program {
	t.Helper()
	o.Lang, o.Shape, o.Root = "dart", shape, repoRoot(t)
	p, err := GenerateChecked(o)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func srcText(p Program, name string) string {
	for _, s := range p.Sources {
		if s.Name == name {
			return string(s.Text)
		}
	}
	return ""
}

func rustWrapProgram(t *testing.T, o Options) Program {
	t.Helper()
	o.Lang, o.Shape, o.Root = "rust", "wrap", repoRoot(t)
	p, err := GenerateChecked(o)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// rustEnvOK skips the test where rustc is not on PATH (the Go job may run some of these with no Rust). rustc may be there
// while linking fails (a macOS host with no SDK reachable): then the build tests cannot run, so they skip, except when the
// environment variable CI is set, where a skip would go unnoticed (CI runs without -v) and the test fails instead.
func rustEnvOK(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("rustc"); err != nil {
		t.Skip("rustc not on PATH")
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "main.rs")
	if err := os.WriteFile(src, []byte("fn main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("rustc", "--edition=2024", "-o", filepath.Join(dir, "x"), src).CombinedOutput(); err != nil {
		fail := t.Skipf
		if os.Getenv("CI") != "" {
			fail = t.Fatalf
		}
		fail("rustc cannot build a program here: %v\n%s", err, out)
	}
}
