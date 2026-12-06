package truthdiff

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// copyTree copies harness/coverage/testdata into a new tree.
func covTree(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS("../coverage/testdata")); err != nil {
		t.Fatal(err)
	}
	return root
}

func covDiff(t *testing.T, o, n string) ([]Change, []Warning) {
	t.Helper()
	cs, ws, err := DiffW(DirTree{o}, DirTree{n}, []string{"coverage"})
	if err != nil {
		t.Fatal(err)
	}
	return cs, ws
}

func TestCoverageSameTree(t *testing.T) {
	root := covTree(t)
	rows, err := RowsOf(DirTree{root})
	if err != nil || len(rows) == 0 {
		t.Fatalf("rows %d, err %v", len(rows), err)
	}
	if cs, ws := covDiff(t, root, root); len(cs) != 0 || len(ws) != 0 {
		t.Fatalf("got %+v %+v", cs, ws)
	}
}

func TestCoverageStateChange(t *testing.T) {
	rows, _ := RowsOf(DirTree{covTree(t)})
	var todo string
	for _, r := range rows {
		if r.Fields["state"] == "todo" {
			todo = r.Key
			break
		}
	}
	if todo == "" {
		t.Skip("no todo row in testdata")
	}
	// Turning a todo row into a template row means a fixture and a table
	// edit; compare the registered kind on literal rows instead.
	k := kinds["coverage"]
	a := Row{Kind: "coverage", Key: todo, Fields: map[string]any{"state": "todo", "reason": "r"}}
	b := Row{Kind: "coverage", Key: todo, Fields: map[string]any{"state": "template", "reason": "r"}}
	cs := k.Pair(k, []Row{a}, []Row{b})
	if len(cs) != 1 || cs[0].Class != Verdict || cs[0].Old["state"] != "todo" || cs[0].New["state"] != "template" {
		t.Fatalf("got %+v", cs)
	}
}

func TestCoverageAddedRemoved(t *testing.T) {
	o, n := covTree(t), covTree(t)
	// Remove one go fixture row's template row file by deleting a rows file entry:
	// the simplest edit is dropping the whole go table in the new tree.
	if err := os.RemoveAll(filepath.Join(n, "templates", "go")); err != nil {
		t.Fatal(err)
	}
	cs, _ := covDiff(t, o, n)
	var rem int
	for _, c := range cs {
		if c.Class == Removed {
			rem++
		}
	}
	if rem == 0 {
		t.Fatalf("got %+v", cs)
	}
	cs, _ = covDiff(t, n, o)
	var add int
	for _, c := range cs {
		if c.Class == Added {
			add++
		}
	}
	if add != rem {
		t.Fatalf("added %d, removed %d", add, rem)
	}
}

func TestCoverageWarning(t *testing.T) {
	good, bad := covTree(t), covTree(t)
	rows := filepath.Join(bad, "templates", "go", "rows")
	entries, _ := os.ReadDir(rows)
	for _, e := range entries {
		if err := os.WriteFile(filepath.Join(rows, e.Name()), []byte("{ not a table"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cs, ws := covDiff(t, good, bad)
	if len(cs) != 0 || len(ws) != 1 || ws[0].Kind != "coverage" {
		t.Fatalf("got %+v %+v", cs, ws)
	}
}

func TestCoverageGitTree(t *testing.T) {
	if exec.Command("git", "rev-parse", "-q", "--verify", "HEAD").Run() != nil {
		t.Skip("no HEAD")
	}
	rows, err := RowsOf(GitTree{Ref: "HEAD", Dir: ".."})
	if err != nil || len(rows) == 0 {
		t.Fatalf("rows %d, err %v", len(rows), err)
	}
}

func TestCoverageTags(t *testing.T) {
	for _, tag := range []string{"v0.2.0", "v0.3.0"} {
		if exec.Command("git", "rev-parse", "-q", "--verify", "refs/tags/"+tag).Run() != nil {
			t.Skipf("tag %s absent", tag)
		}
	}
	cs, ws, err := DiffW(GitTree{Ref: "v0.2.0", Dir: ".."}, GitTree{Ref: "v0.3.0", Dir: ".."}, []string{"coverage"})
	if err != nil || len(ws) != 0 {
		t.Fatalf("err %v warnings %+v", err, ws)
	}
	n := map[string]int{}
	for _, c := range cs {
		n[c.Class]++
	}
	changed := n[Verdict] + n[Fields] + n[Moved]
	if n[Removed] != 1 || n[Added] != 11 || changed != 608 {
		t.Fatalf("got %v", n)
	}
}
