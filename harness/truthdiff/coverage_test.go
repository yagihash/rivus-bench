package truthdiff

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

// covTree copies harness/coverage/testdata into a new tree.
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
	if len(cs) != 1 || cs[0].Class != Added || cs[0].Old["state"] != "todo" || cs[0].New["state"] != "template" {
		t.Fatalf("got %+v", cs)
	}
}

func TestCoverageAddedRemoved(t *testing.T) {
	o, n := covTree(t), covTree(t)
	// Drop the whole go table from the new tree: every go row is then removed
	// (old to new) or added (new to old).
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

func TestCoverageLangFilter(t *testing.T) {
	o, n := covTree(t), covTree(t)
	if err := os.RemoveAll(filepath.Join(n, "templates", "go")); err != nil {
		t.Fatal(err)
	}
	cs, _ := covDiff(t, o, n)
	if len(cs) == 0 {
		t.Fatal("no changes")
	}
	for _, c := range cs {
		if c.Lang != "go" {
			t.Fatalf("lang %q: %+v", c.Lang, c)
		}
	}
	if got := FilterLang(cs, "go"); len(got) != len(cs) {
		t.Fatalf("-lang go kept %d of %d", len(got), len(cs))
	}
	if got := FilterLang(cs, "dart"); len(got) != 0 {
		t.Fatalf("-lang dart kept %+v", got)
	}
}

func TestCoverageTruthNotCompared(t *testing.T) {
	o, n := covTree(t), covTree(t)
	rows, _ := RowsOf(DirTree{n})
	var fx string
	for _, r := range rows {
		if r.Lang == "go" && r.Fixture != "" {
			fx = r.Fixture
			break
		}
	}
	if fx == "" {
		t.Skip("no go row with a fixture in testdata")
	}
	dir := filepath.Join(n, "truth", "go")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, fx+".cfg.json"), []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if cs, ws := covDiff(t, o, n); len(cs) != 0 || len(ws) != 0 {
		t.Fatalf("got %+v %+v", cs, ws)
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
	// A small committed tree: the reader is the same for every language.
	root := covTree(t)
	commitTree(t, root)
	rows, err := RowsOf(GitTree{Ref: "HEAD", Dir: root})
	if err != nil || len(rows) == 0 {
		t.Fatalf("rows %d, err %v", len(rows), err)
	}
	want, err := RowsOf(DirTree{root})
	byKey := func(rs []Row) {
		sort.Slice(rs, func(i, j int) bool { return rs[i].Kind+rs[i].Key < rs[j].Kind+rs[j].Key })
	}
	byKey(rows)
	byKey(want)
	if err != nil || !reflect.DeepEqual(rows, want) {
		t.Fatalf("git rows differ from dir rows: %v", err)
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

func TestCoverageFilledCell(t *testing.T) {
	k := kinds["coverage"]
	cases := []struct {
		from, to string
		want     string
	}{
		{"not_built", "template", Added},
		{"todo", "template", Added},
		{"template", "todo", Verdict},
		{"template", "not_built", Verdict},
		{"template", "n/a", Verdict},
		{"n/a", "template", Verdict},
		{"todo", "n/a", Verdict},
		{"n/a", "todo", Verdict},
		{"not_built", "todo", Verdict},
	}
	for _, c := range cases {
		a := Row{Kind: "coverage", Key: "go-x", Fields: map[string]any{"state": c.from}}
		b := Row{Kind: "coverage", Key: "go-x", Fields: map[string]any{"state": c.to}}
		cs := k.Pair(k, []Row{a}, []Row{b})
		if len(cs) != 1 || cs[0].Class != c.want {
			t.Errorf("%s -> %s: got %+v, want %s", c.from, c.to, cs, c.want)
		}
	}
	// The rule is for coverage only.
	f := kinds["flow"]
	a := Row{Kind: "flow", Key: "k", Fields: map[string]any{"state": "todo"}}
	b := Row{Kind: "flow", Key: "k", Fields: map[string]any{"state": "template"}}
	if c, ok := Compare(f, a, b); !ok || c.Class == Added {
		t.Errorf("flow: got %+v", c)
	}
}

func progDoc(state string, withProg bool) []byte {
	if !withProg {
		return []byte(`{"rows":[{"id":"go-x","kind":"stmt","state":"template"}]}`)
	}
	return []byte(`{"rows":[{"id":"go-x","kind":"stmt","state":"template"}],"programs":{"go":{"rows":[` +
		`{"id":"go-prog-shop","program":"shop","state":"` + state + `","reason":"r","reached":3}]}}}`)
}

func progRows(t *testing.T, state string, with bool) []Row {
	t.Helper()
	rows, err := rowsOfJSON(progDoc(state, with))
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

func TestCoverageProgramsRead(t *testing.T) {
	rows := progRows(t, "template", true)
	var p *Row
	for i := range rows {
		if rows[i].Key == "go-prog-shop" {
			p = &rows[i]
		}
	}
	if len(rows) != 2 || p == nil || p.Lang != "go" || p.Fixture != "prog-shop" || p.Kind != "coverage" {
		t.Fatalf("got %+v", rows)
	}
	for i := 0; i < 50; i++ { // the order is the same every time: base rows first
		again := progRows(t, "template", true)
		if again[0].Key != "go-x" || again[1].Key != "go-prog-shop" {
			t.Fatalf("run %d: order %s, %s", i, again[0].Key, again[1].Key)
		}
	}
	if got := progRows(t, "", false); len(got) != 1 || got[0].Key != "go-x" { // no programs: as before
		t.Fatalf("got %+v", got)
	}
}

func TestCoverageProgramsAddedAndChanged(t *testing.T) {
	k := kinds["coverage"]
	cs := k.Pair(k, progRows(t, "", false), progRows(t, "template", true))
	if len(cs) != 1 || cs[0].Class != Added || !progCoverage(cs[0]) {
		t.Fatalf("added: %+v", cs)
	}
	cs = k.Pair(k, progRows(t, "todo", true), progRows(t, "template", true))
	if len(cs) != 1 || cs[0].Class != Added || cs[0].Old["state"] != "todo" || !progCoverage(cs[0]) {
		t.Fatalf("todo to template: %+v", cs)
	}
	cs = k.Pair(k, progRows(t, "template", true), progRows(t, "n/a", true))
	if len(cs) != 1 || cs[0].Class == Added || cs[0].Key != "go-prog-shop" {
		t.Fatalf("state change: %+v", cs)
	}
}
