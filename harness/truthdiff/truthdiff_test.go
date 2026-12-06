package truthdiff

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func tree(t *testing.T, files map[string]string) Tree {
	t.Helper()
	root := t.TempDir()
	for p, c := range files {
		full := filepath.Join(root, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return DirTree{root}
}

const base = `{"fixture":"f","flow":true,"func":"a","id":"x","implicit":false,"sink":"fixture.go:5:1","source":"fixture.go:3:1","type":"int"}` + "\n"

func flowTree(t *testing.T, content string) Tree {
	return tree(t, map[string]string{"truth/go/f.flow.jsonl": content})
}

func diff(t *testing.T, o, n string) []Change {
	t.Helper()
	cs, err := Diff(flowTree(t, o), flowTree(t, n), []string{"flow"})
	if err != nil {
		t.Fatal(err)
	}
	return cs
}

func TestFlowClasses(t *testing.T) {
	other := strings.Replace(base, `"id":"x"`, `"id":"y"`, 1)
	cases := []struct {
		name, old, new, class string
		n                     int
	}{
		{"same", base, base, "", 0},
		{"added", base, base + other, Added, 1},
		{"removed", base + other, base, Removed, 1},
		{"moved", base, strings.Replace(base, "fixture.go:5:1", "fixture.go:9:1", 1), Moved, 1},
		{"verdict", base, strings.Replace(base, `"implicit":false`, `"implicit":true`, 1), Verdict, 1},
		{"fields", base, strings.Replace(base, `"func":"a"`, `"func":"b"`, 1), Fields, 1},
		{"type default", base, strings.Replace(base, `,"type":"int"`, "", 1), "", 0},
		{"type changed", base, strings.Replace(base, `"type":"int"`, `"type":"string"`, 1), Verdict, 1},
	}
	for _, c := range cases {
		cs := diff(t, c.old, c.new)
		if len(cs) != c.n || (c.n > 0 && cs[0].Class != c.class) {
			t.Errorf("%s: got %+v", c.name, cs)
		}
	}
}

func TestFlowDuplicateKey(t *testing.T) {
	_, err := Diff(flowTree(t, base+base), flowTree(t, base), []string{"flow"})
	if err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("want duplicate key error, got %v", err)
	}
}

func TestUnknownKind(t *testing.T) {
	if _, err := Diff(flowTree(t, base), flowTree(t, base), []string{"nope"}); err == nil {
		t.Fatal("want error")
	}
}

func TestOwnTruthIsDeterministic(t *testing.T) {
	root := filepath.Join("..", "..")
	if _, err := os.Stat(filepath.Join(root, "truth")); err != nil {
		t.Skip("no truth/")
	}
	cs, err := Diff(DirTree{root}, DirTree{root}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(cs) != 0 {
		t.Fatalf("%d changes between a tree and itself", len(cs))
	}
}

func TestGitTree(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	root := t.TempDir()
	run := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-q")
	p := filepath.Join(root, "truth/go/f.flow.jsonl")
	os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, []byte(base), 0o644)
	run("add", ".")
	run("commit", "-q", "-m", "x")
	cs, err := Diff(GitTree{Ref: "HEAD", Dir: root}, DirTree{root}, []string{"flow"})
	if err != nil || len(cs) != 0 {
		t.Fatalf("git vs dir: %v %+v", err, cs)
	}
}

func TestNoTruthImport(t *testing.T) {
	// Direct imports only: harness/coverage (the coverage kind) needs it itself.
	out, err := exec.Command("go", "list", "-f", `{{join .Imports " "}}`, ".").Output()
	if err != nil {
		t.Skipf("go list: %v", err)
	}
	for _, l := range strings.Fields(string(out)) {
		if strings.HasSuffix(l, "/harness/truth") || strings.Contains(l, "/harness/truth/") {
			t.Fatalf("imports %s", l)
		}
	}
}
