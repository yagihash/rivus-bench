package truthdiff

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/testtool"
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
	cs, err := diffAllKinds(worktree, worktree)
	if err != nil {
		t.Fatal(err)
	}
	if len(cs) != 0 {
		t.Fatalf("%d changes between a tree and itself", len(cs))
	}
}

func TestGitTree(t *testing.T) {
	testtool.Need(t, "git")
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
		testtool.Unavailable(t, "go list: %v", err)
	}
	for _, l := range strings.Fields(string(out)) {
		if strings.HasSuffix(l, "/harness/truth") || strings.Contains(l, "/harness/truth/") {
			t.Fatalf("imports %s", l)
		}
	}
}

func classCounts(cs []Change) map[string]int {
	m := map[string]int{}
	for _, c := range cs {
		m[c.Class]++
	}
	return m
}

func TestBodilessList(t *testing.T) {
	a := `[
{"col":7,"fixture":"f","kind":"implicit-default","line":5,"name":"Box","type":"Box"},
{"col":3,"fixture":"g","kind":"implicit-default","line":9,"name":"B","type":"B"}
]`
	b := `[
{"col":7,"fixture":"f","kind":"implicit-default","line":6,"name":"Box","type":"Box"},
{"col":3,"fixture":"g","kind":"implicit-default","line":9,"name":"B","type":"B"},
{"col":1,"fixture":"h","kind":"lazy-init","line":2,"name":"L","type":"L"}
]`
	mk := func(s string) Tree { return tree(t, map[string]string{"truth/dart/_bodiless_ctors.json": s}) }
	cs, err := Diff(mk(a), mk(b), []string{"lists"})
	if err != nil {
		t.Fatal(err)
	}
	if got := classCounts(cs); got[Added] != 1 || got[Moved] != 1 || got[Removed] != 0 || len(cs) != 2 {
		t.Errorf("got %+v", cs)
	}
	// an old tree without the file: every row is added
	cs, _ = Diff(tree(t, map[string]string{"truth/dart/x.flow.jsonl": ""}), mk(b), []string{"lists"})
	if got := classCounts(cs); got[Added] != 3 || len(cs) != 3 {
		t.Errorf("absent file: got %+v", cs)
	}
}

func TestMetaToolchain(t *testing.T) {
	mk := func(v string) Tree {
		return tree(t, map[string]string{"truth/go/_meta.json": `{"lang":"go","schema":1,"toolchain":"` + v + `"}`})
	}
	cs, err := Diff(mk("go1.27.3"), mk("go1.27.4"), []string{"lists"})
	if err != nil {
		t.Fatal(err)
	}
	if len(cs) != 1 || cs[0].Class != Fields || cs[0].Key != "go" || cs[0].New["toolchain"] != "go1.27.4" {
		t.Errorf("got %+v", cs)
	}
	tc, err := Toolchains(mk("go1.27.4"))
	if err != nil || tc["go"] != "go1.27.4" {
		t.Errorf("Toolchains: %v %v", tc, err)
	}
}

func TestPerfPrograms(t *testing.T) {
	row := func(id, src string) string {
		return `{"fixture":"chain-n3","flow":true,"func":"c0","id":"` + id + `","implicit":false,"sink":"p0/u.dart:5:3","source":"` + src + `","type":"int"}` + "\n"
	}
	meta := `{"counts":{"rows":2},"toolchain":"3.14.1"}`
	old := tree(t, map[string]string{
		"perf/dart/chain/n3/flow.jsonl": row("a", "run.dart:1:1") + row("b", "run.dart:2:1"),
		"perf/dart/chain/n3/meta.json":  meta,
		"perf/dart/gone/n3/flow.jsonl":  row("a", "run.dart:1:1"),
	})
	nw := tree(t, map[string]string{
		"perf/dart/chain/n3/flow.jsonl": row("a", "run.dart:9:1") + row("b", "run.dart:2:1"),
		"perf/dart/chain/n3/meta.json":  strings.Replace(meta, "3.14.1", "3.14.2", 1),
		"perf/dart/nest/n3/flow.jsonl":  row("a", "run.dart:1:1") + row("b", "run.dart:2:1") + row("c", "run.dart:3:1"),
		"perf/dart/nest/n3/meta.json":   meta,
	})
	cs, err := Diff(old, nw, []string{"perf"})
	if err != nil {
		t.Fatal(err)
	}
	if got := classCounts(cs); got[Added] != 1 || got[Removed] != 1 || got[Moved] != 1 || got[Fields] != 1 || len(cs) != 4 {
		t.Fatalf("got %+v", cs)
	}
	for _, c := range cs {
		if c.Class == Added && c.New["rows"] != json.Number("3") {
			t.Errorf("added program: %+v", c)
		}
		if c.Class == Removed && c.Old["rows"] != json.Number("1") {
			t.Errorf("removed program: %+v", c)
		}
	}
}

// A program in both trees that gains a flow row is one added perf row: the perf count of the JSON report is 1.
func TestPerfRowGainedCountsInJSON(t *testing.T) {
	row := func(id string) string {
		return `{"fixture":"chain-n3","flow":true,"func":"c0","id":"` + id + `","implicit":false,"sink":"p0/u.dart:5:3","source":"run.dart:1:1","type":"int"}` + "\n"
	}
	meta := `{"counts":{"rows":1},"toolchain":"3.14.1"}`
	old := tree(t, map[string]string{"perf/dart/chain/n3/flow.jsonl": row("a"), "perf/dart/chain/n3/meta.json": meta})
	nw := tree(t, map[string]string{"perf/dart/chain/n3/flow.jsonl": row("a") + row("b"), "perf/dart/chain/n3/meta.json": meta})
	cs, err := Diff(old, nw, []string{"perf"})
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := WriteJSON(&b, Report{Old: "WORKTREE", New: "WORKTREE", Kinds: []string{"perf"}, Changes: cs}); err != nil {
		t.Fatal(err)
	}
	var rep struct {
		Summary []struct {
			Kind  string
			Added int
		}
	}
	if err := json.Unmarshal(b.Bytes(), &rep); err != nil {
		t.Fatal(err)
	}
	for _, s := range rep.Summary {
		if s.Kind == "perf" && s.Added == 1 {
			return
		}
	}
	t.Errorf("no perf summary with 1 added: %s", b.String())
}

// tagTree returns the tree of a tag, or skips when the tag is absent.
func tagTree(t *testing.T, tag string) Tree {
	t.Helper()
	if err := exec.Command("git", "rev-parse", "--verify", "-q", tag+"^{commit}").Run(); err != nil {
		t.Skipf("no tag %s", tag)
	}
	return GitTree{Ref: tag}
}

func TestRealBodilessV031ToV040(t *testing.T) {
	cs, err := Diff(tagTree(t, "v0.3.1"), tagTree(t, "v0.4.0"), []string{"lists"})
	if err != nil {
		t.Fatal(err)
	}
	if got := classCounts(cs); got[Removed] != 0 || got[Added] != 2 || got[Moved] == 0 {
		t.Errorf("got %v", got)
	}
}

func TestRealPerfV040ToV050(t *testing.T) {
	cs, err := Diff(tagTree(t, "v0.4.0"), tagTree(t, "v0.5.0"), []string{"perf"})
	if err != nil {
		t.Fatal(err)
	}
	progs, rows := 0, 0
	for _, c := range cs {
		if c.Class == Added {
			progs++
			n, _ := c.New["rows"].(json.Number).Int64()
			rows += int(n)
		}
	}
	if progs != 42 || rows != 1488 {
		t.Errorf("programs %d rows %d", progs, rows)
	}
}
