package main

import (
	"bytes"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/testtool"
)

// referenceCopy copies testdata/reference to a temporary directory and turns each {{NBSP}}
// placeholder into U+00A0, so the repository holds no invisible character (see
// harness/hiddenunicode). The Rust Reference's HTML has a no-break space before the arrow.
func referenceCopy(t *testing.T) string {
	t.Helper()
	dst := t.TempDir()
	src := "testdata/reference"
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		out := filepath.Join(dst, rel)
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return err
		}
		return os.WriteFile(out, bytes.ReplaceAll(b, []byte("{{NBSP}}"), []byte("\u00a0")), 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dst, "loop-expr.html"))
	if err != nil || !strings.Contains(string(b), "\u00a0") {
		t.Fatalf("the copy has no U+00A0: %v", err)
	}
	return dst
}

func TestProductions(t *testing.T) {
	got, err := productions(referenceCopy(t))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"loop-expr.InfiniteLoop", "loop-expr.LoopExpression", "sub/inner.A_B1", "sub/inner.InfiniteLoop"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestFailsWithoutProductions(t *testing.T) {
	if _, err := productions("testdata/empty"); err == nil {
		t.Error("no error for a Reference without productions")
	}
	if _, err := productions("testdata/missing"); err == nil {
		t.Error("no error for a missing directory")
	}
}

// TestKinds checks kinds.txt against the toolchain's Reference. Without rust-docs (rustc or
// the component missing) a local run skips it and CI fails (testtool.Unavailable).
func TestKinds(t *testing.T) {
	dir, err := referenceDir()
	if err != nil {
		testtool.Unavailable(t, "%v", err)
	}
	if _, err := os.Stat(dir); err != nil {
		testtool.Unavailable(t, "rust-docs: %v", err)
	}
	var buf bytes.Buffer
	if err := write(&buf, "", false, "kinds.txt"); err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("kinds.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(want) != buf.String() {
		t.Error("kinds.txt differs from the lister output; regenerate: go run ./grammar/rust > grammar/rust/kinds.txt")
	}
	if !strings.Contains(buf.String(), ".LoopExpression\n") {
		t.Error("missing LoopExpression")
	}
}

// TestOnlyDefinitions: an id `grammar-…` is a production only when it is the left-hand side of a
// `→` rule; a heading anchor (notation.html's grammar-visualizations) and a plain span are not.
func TestOnlyDefinitions(t *testing.T) {
	got, err := productions(referenceCopy(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range got {
		if strings.HasSuffix(k, ".visualizations") || strings.HasSuffix(k, ".NotDefinition") || strings.HasSuffix(k, ".Other") {
			t.Errorf("%s is not a production definition", k)
		}
	}
}

// TestSplitList: the variants come from the alternatives of the right-hand sides; the operand
// `Expression` and the optional `-` of LiteralPattern are not variants, and LiteralPattern takes
// the alternatives of LiteralExpression.
func TestSplitList(t *testing.T) {
	got, err := splitList("testdata/split")
	if err != nil {
		t.Fatal(err)
	}
	const lit = "CHAR_LITERAL RAW_C_STRING_LITERAL true false"
	var want []string
	for _, k := range []string{"expressions/literal-expr.LiteralExpression", "patterns.LiteralPattern"} {
		for _, l := range strings.Fields(lit) {
			want = append(want, k+" "+l)
		}
	}
	for _, l := range []string{"ArithmeticOrLogicalExpression + & <<", "ComparisonExpression != >=", "CompoundAssignmentExpression += <<="} {
		f := strings.Fields(l)
		for _, op := range f[1:] {
			want = append(want, "expressions/operator-expr."+f[0]+" "+op)
		}
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %q\nwant %q", got, want)
	}
	if _, err := splitList(referenceCopy(t)); err == nil {
		t.Error("no error for a Reference without the split productions")
	}
}

// TestOperatorsList checks operators.txt against the toolchain's Reference (without rust-docs as TestKinds).
func TestOperatorsList(t *testing.T) {
	dir, err := referenceDir()
	if err != nil {
		testtool.Unavailable(t, "%v", err)
	}
	if _, err := os.Stat(dir); err != nil {
		testtool.Unavailable(t, "rust-docs: %v", err)
	}
	var buf bytes.Buffer
	if err := write(&buf, "", true, ""); err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("operators.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(want) != buf.String() {
		t.Error("operators.txt differs from the lister output; regenerate: go run ./grammar/rust -operators > grammar/rust/operators.txt")
	}
}

// TestFailsOnLostProductions: a chapter with a grammar block and no production, or far fewer
// productions than the committed list, is an error and not a short list.
func TestFailsOnLostProductions(t *testing.T) {
	if _, err := productions("testdata/lost"); err == nil || !strings.Contains(err.Error(), "changed") {
		t.Errorf("no error for a chapter whose markup lost its productions: %v", err)
	}
	dir := t.TempDir()
	base := dir + "/kinds.txt"
	if err := os.WriteFile(base, []byte(strings.Repeat("a.A\n", 20)), 0o644); err != nil {
		t.Fatal(err)
	}
	few := make([]string, 20-maxDrop)
	if err := checkDrop(few, base); err != nil {
		t.Errorf("a drop within the margin failed: %v", err)
	}
	if err := checkDrop(few[:len(few)-1], base); err == nil {
		t.Error("no error for a drop beyond the margin")
	}
	if err := checkDrop(nil, dir+"/missing"); err == nil {
		t.Error("a missing baseline was skipped silently")
	}
	if err := checkDrop(nil, ""); err != nil {
		t.Errorf("an empty -baseline did not turn the check off: %v", err)
	}
}

// TestBaselineEmptiedByRedirect: `go run ./grammar/rust > kinds.txt` empties the baseline before it is read;
// the committed list is then taken from HEAD.
func TestBaselineEmptiedByRedirect(t *testing.T) {
	testtool.Need(t, "git")
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	base := dir + "/kinds.txt"
	if err := os.WriteFile(base, []byte(strings.Repeat("a.A\n", 20)), 0o644); err != nil {
		t.Fatal(err)
	}
	run("init", "-q")
	run("add", "kinds.txt")
	run("commit", "-q", "-m", "x", "--author=t <t@example.com>")
	if err := os.WriteFile(base, nil, 0o644); err != nil { // what the shell redirect does
		t.Fatal(err)
	}
	if err := checkDrop(make([]string, 20-maxDrop), base); err != nil {
		t.Errorf("a drop within the margin failed: %v", err)
	}
	if err := checkDrop(make([]string, 20-maxDrop-1), base); err == nil {
		t.Error("the drop check did not run on an emptied baseline")
	}
}

// TestModuleRoot: the default baseline is found from a subdirectory of the module.
func TestModuleRoot(t *testing.T) {
	root, err := moduleRoot() // the test runs in grammar/rust
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(root + "/grammar/rust/kinds.txt"); err != nil {
		t.Errorf("the default baseline is not below the module root %s: %v", root, err)
	}
}

// TestSplitErrors: an alternative with text the reader does not understand, and one with
// not exactly one variant token, are errors.
func TestSplitErrors(t *testing.T) {
	for dir, want := range map[string]string{"split-unread": "unread text", "split-two": "want 1"} {
		_, err := splitList("testdata/" + dir)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want an error with %q", dir, err, want)
		}
	}
}
