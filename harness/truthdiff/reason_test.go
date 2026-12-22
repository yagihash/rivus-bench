package truthdiff

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type fakeGit struct {
	log map[string][]Commit // by path
	pr  map[string][]string // by merge sha
}

func (g fakeGit) Log(_, _ string, p ...string) ([]Commit, error) { return g.log[p[0]], nil }
func (g fakeGit) PRCommits(m string) ([]string, error)           { return g.pr[m], nil }

type fakeTC struct {
	oldTree  Tree
	old, new map[string]string
}

func (f fakeTC) Toolchains(t Tree) (map[string]string, error) {
	if t == f.oldTree {
		return f.old, nil
	}
	return f.new, nil
}

func mergeCommit(sha string, n int, title string) Commit {
	return Commit{sha, "Merge pull request #" + itoa(n) + " from x/y", title + "\n"}
}

func itoa(n int) string {
	return string(rune('0'+n/100%10)) + string(rune('0'+n/10%10)) + string(rune('0'+n%10))
}

func classify(t *testing.T, c Change, ctx Context) Change {
	t.Helper()
	if ctx.Old == nil {
		ctx.Old = flowTree(t, base)
	}
	cs := []Change{c}
	if err := Classify(cs, ctx); err != nil {
		t.Fatal(err)
	}
	return cs[0]
}

var onFixture = Change{Kind: "flow", Lang: "go", Fixture: "f", Key: "go/f/y", Class: Verdict}

func TestStructure(t *testing.T) {
	for _, tc := range []struct {
		name string
		c    Change
		want string
	}{
		{"moved", Change{Kind: "flow", Lang: "go", Fixture: "f", Class: Moved}, Positions},
		{"new fixture", Change{Kind: "flow", Lang: "go", Fixture: "g", Class: Added}, NewSyntax},
		{"new variant", Change{Kind: "flow", Lang: "go", Fixture: "f", Class: Added}, NewVariant},
		{"new program", Change{Kind: "perf", Lang: "go", Fixture: "p", Class: Added}, NewProgram},
		{"derived", Change{Kind: "calls", Lang: "go", Fixture: "f", Class: Fields, New: map[string]any{"derived": "static"}, Old: map[string]any{}}, MethodChange},
		{"no class", onFixture, Unknown},
	} {
		if got := classify(t, tc.c, Context{}); got.Reason != tc.want {
			t.Errorf("%s: %s, want %s", tc.name, got.Reason, tc.want)
		}
	}
}

func TestToolchain(t *testing.T) {
	old := flowTree(t, base)
	nw := flowTree(t, base)
	tc := fakeTC{oldTree: old, old: map[string]string{"go": "go1", "rust": "r"}, new: map[string]string{"go": "go2", "rust": "r"}}
	if got := classify(t, onFixture, Context{Old: old, New: nw, Toolchains: tc}); got.Reason != ToolchainUpdate {
		t.Errorf("got %s", got.Reason)
	}
	other := onFixture
	other.Lang = "rust"
	if got := classify(t, other, Context{Old: old, New: nw, Toolchains: tc}); got.Reason != Unknown {
		t.Errorf("other language: %s", got.Reason)
	}
}

func TestPRRules(t *testing.T) {
	p := "truth/go/f.flow.jsonl"
	git := func(c Commit, pr ...string) GitLog {
		return fakeGit{log: map[string][]Commit{p: {c, mergeCommit("old", 1, "fix: older")}}, pr: map[string][]string{c.SHA: pr}}
	}
	for _, tc := range []struct {
		name string
		g    GitLog
		pr   int
		want string
	}{
		{"fix", git(mergeCommit("m", 7, "fix(go): x")), 7, TemplateFix},
		{"feat", git(mergeCommit("m", 8, "feat(go): x")), 8, MethodChange},
		{"chore", git(mergeCommit("m", 9, "chore: x")), 9, Unknown},
		{"trailer over prefix", git(mergeCommit("m", 10, "fix: x"), "feat: a", "b\n\nTruth-Reason: toolchain-update\n"), 10, ToolchainUpdate},
		{"squash", git(Commit{"s", "fix: y (#5)", ""}), 0, TemplateFix},
		{"squash trailer of an earlier commit", git(Commit{"s", "feat: y (#5)", "* feat: a\n\nTruth-Reason: new-variant\n\n* fix: b\n\n* wip\n"}), 0, NewVariant},
		{"squash with a bad trailer first", git(Commit{"s", "feat: y (#5)", "* a\n\nTruth-Reason: bogus\n\n* b\n\nTruth-Reason: positions\n"}), 0, Positions},
		{"squash trailer", git(Commit{"s", "feat: y", "Truth-Reason: new-variant\n"}), 0, NewVariant},
		{"untouched path", fakeGit{}, 0, Unknown},
	} {
		got := classify(t, onFixture, Context{Git: tc.g})
		if got.Reason != tc.want || got.PR != tc.pr {
			t.Errorf("%s: %s #%d, want %s #%d", tc.name, got.Reason, got.PR, tc.want, tc.pr)
		}
	}
}

// GitHub's merge ref of a pull request: the newest commit is "Merge <head> into <base>"; the title is not in git.
func TestSyntheticMergeOfAPullRequest(t *testing.T) {
	sha := strings.Repeat("a", 40)
	merge := Commit{"s", "Merge " + sha + " into " + strings.Repeat("b", 40), ""}
	c := Change{Kind: "flow", Lang: "go", Fixture: "f", Class: Verdict, Key: "go/f/y"}
	for _, tc := range []struct {
		name, title string
		commits     []string
		want        string
	}{
		{"title", "fix: x", []string{"wip\n"}, TemplateFix},
		{"trailer of any commit", "docs: x", []string{"wip\n", "a\n\nTruth-Reason: new-variant\n"}, NewVariant},
		{"nothing", "docs: x", []string{"wip\n"}, Unknown},
	} {
		g := fakeGit{log: map[string][]Commit{"truth/go/f.flow.jsonl": {merge}}, pr: map[string][]string{"s": tc.commits}}
		if got := classify(t, c, Context{Git: g, PRTitle: tc.title}); got.Reason != tc.want {
			t.Errorf("%s: %s, want %s", tc.name, got.Reason, tc.want)
		}
	}
}

func TestPrecedence(t *testing.T) {
	g := fakeGit{log: map[string][]Commit{"truth/go/f.flow.jsonl": {mergeCommit("m", 7, "fix: x")}}}
	// structure beats the PR
	moved := Change{Kind: "flow", Lang: "go", Fixture: "f", Class: Moved, Key: "go/f/y"}
	if got := classify(t, moved, Context{Git: g}); got.Reason != Positions || got.PR != 7 {
		t.Errorf("structure: %+v", got)
	}
	// reasons.json beats everything, by PR or by row
	for _, o := range []Override{{PR: 7, Class: NewVariant}, {Kind: "flow", Lang: "go", Fixture: "f", ID: "y", Class: NewVariant}} {
		if got := classify(t, moved, Context{Git: g, Overrides: []Override{o}}); got.Reason != NewVariant {
			t.Errorf("override %+v: %s", o, got.Reason)
		}
	}
	if got := classify(t, moved, Context{Git: g, Overrides: []Override{{PR: 8, Class: NewVariant}}}); got.Reason != Positions {
		t.Errorf("other PR: %s", got.Reason)
	}
}

func TestOverrideMatchesAllFields(t *testing.T) {
	c := Change{Kind: "flow", Lang: "go", Fixture: "f", Key: "go/f/y", PR: 7}
	for _, tc := range []struct {
		o    Override
		want bool
	}{
		{Override{PR: 7}, true},
		{Override{PR: 7, Lang: "dart"}, false},
		{Override{PR: 7, Kind: "calls"}, false},
		{Override{PR: 7, Fixture: "g"}, false},
		{Override{PR: 7, ID: "z"}, false},
		{Override{PR: 7, Lang: "go", ID: "y"}, true},
		{Override{PR: 8, Lang: "go"}, false},
	} {
		if got := tc.o.matches(c); got != tc.want {
			t.Errorf("%+v: %v", tc.o, got)
		}
	}
}

func TestAllPRsKept(t *testing.T) {
	g := fakeGit{log: map[string][]Commit{"truth/go/f.flow.jsonl": {mergeCommit("m", 7, "chore: x"), mergeCommit("n", 5, "docs: y"), {"s", "feat: z", ""}}}}
	got := classify(t, onFixture, Context{Git: g})
	want := []PRRef{{7, "chore: x"}, {5, "docs: y"}, {0, "feat: z"}}
	if len(got.PRs) != 3 || got.PRs[0] != want[0] || got.PRs[1] != want[1] || got.PRs[2] != want[2] {
		t.Errorf("PRs %+v", got.PRs)
	}
}

func TestWorktreePairSkipsGit(t *testing.T) {
	g := fakeGit{log: map[string][]Commit{"truth/go/f.flow.jsonl": {mergeCommit("m", 7, "fix: x")}}}
	got := classify(t, onFixture, Context{Git: g, OldRef: "WORKTREE", NewRef: "WORKTREE"})
	if got.PR != 0 || got.Reason != Unknown {
		t.Errorf("%+v", got)
	}
}

// pathGit answers for any of the pathspecs it knows (fakeGit looks at the first one only).
type pathGit struct{ fakeGit }

func (g pathGit) Log(_, _ string, p ...string) ([]Commit, error) {
	for _, s := range p {
		if l := g.log[s]; l != nil {
			return l, nil
		}
	}
	return nil, nil
}

// A combos coverage cell that is n/a or todo has no truth file: its state is in the cell tables.
func TestComboCellRowWithoutTruth(t *testing.T) {
	cell := Change{Kind: "coverage", Lang: "dart", Fixture: "f", Ctx: "ref", Key: "dart-f@ref", Class: Verdict}
	for _, p := range []string{"templates/dart/combos/na.json", "templates/dart/combos/todo.json", "combos/dart/fixtures/f"} {
		g := pathGit{fakeGit{log: map[string][]Commit{p: {mergeCommit("m", 7, "fix(dart): x")}}}}
		if got := classify(t, cell, Context{Git: g}); got.Reason != TemplateFix || got.PR != 7 {
			t.Errorf("%s: %s #%d, want %s #7", p, got.Reason, got.PR, TemplateFix)
		}
	}
}

// A cell that has a truth file keeps the PR of its truth, not the newest PR that edited the cell tables.
func TestComboCellTruthBeatsTables(t *testing.T) {
	cell := Change{Kind: "coverage", Lang: "dart", Fixture: "f", Ctx: "ref", Key: "dart-f@ref", Class: Verdict}
	g := pathGit{fakeGit{log: map[string][]Commit{
		"combos/dart/truth/f.*":           {mergeCommit("a", 5, "feat(combos): x")},
		"templates/dart/combos/todo.json": {mergeCommit("b", 7, "fix(dart): y")},
	}}}
	if got := classify(t, cell, Context{Git: g}); got.Reason != MethodChange || got.PR != 5 {
		t.Errorf("%s #%d, want %s #5", got.Reason, got.PR, MethodChange)
	}
}

// A :ret cell (G14, any language) is named by the return direction's tables, fixtures and truth.
func TestRetCellReason(t *testing.T) {
	cell := Change{Kind: "coverage", Lang: "rust", Fixture: "f", Ctx: "call", Key: "rust-f@call:ret", Class: Verdict}
	for _, p := range []string{"templates/rust/combos/ret/na.json", "templates/rust/combos/ret/todo.json", "combos/rust/return/fixtures/f"} {
		g := pathGit{fakeGit{log: map[string][]Commit{p: {mergeCommit("m", 7, "feat(combos): x")}}}}
		if got := classify(t, cell, Context{Git: g}); got.Reason != MethodChange || got.PR != 7 {
			t.Errorf("%s: %s #%d, want %s #7", p, got.Reason, got.PR, MethodChange)
		}
	}
	g := pathGit{fakeGit{log: map[string][]Commit{"combos/rust/return/truth/f.*": {mergeCommit("a", 5, "fix(combos): x")}}}}
	if got := classify(t, cell, Context{Git: g}); got.Reason != TemplateFix || got.PR != 5 {
		t.Errorf("truth: %s #%d, want %s #5", got.Reason, got.PR, TemplateFix)
	}
	// The forward cell of the same fixture does not look at the return tables.
	fwd := cell
	fwd.Key = "rust-f@call"
	g = pathGit{fakeGit{log: map[string][]Commit{"templates/rust/combos/ret/na.json": {mergeCommit("m", 7, "feat(combos): x")}}}}
	if got := classify(t, fwd, Context{Git: g}); got.Reason != Unknown {
		t.Errorf("forward cell: %s, want unknown", got.Reason)
	}
}

// G17: an added xmod row (and its coverage cell) of a fixture whose base fixture is in the old tree is a new-variant;
// without the base fixture it stays a new-program.
func TestXmodRowsAreNewVariant(t *testing.T) {
	old := tree(t, map[string]string{"combos/go/fixtures/f/main.go": "package f\n"})
	for _, c := range []Change{
		{Kind: "combo-xmod-flow", Lang: "go", Fixture: "f", Key: "go/xmod/f/x--xmod", Class: Added, Ctx: "xmod"},
		{Kind: "combo-xmod-calls", Lang: "go", Fixture: "f", Key: "k", Class: Added, Ctx: "xwork"},
		{Kind: "coverage", Lang: "go", Fixture: "f", Key: "go-f@xmod", Class: Added, Ctx: "xmod"},
	} {
		if got := classify(t, c, Context{Old: old}); got.Reason != NewVariant {
			t.Errorf("%s: %s", c.Kind, got.Reason)
		}
	}
	c := Change{Kind: "combo-xmod-flow", Lang: "go", Fixture: "g", Key: "go/xmod/g/x--xmod", Class: Added, Ctx: "xmod"}
	if got := classify(t, c, Context{Old: old}); got.Reason != NewProgram {
		t.Errorf("no base fixture: %s", got.Reason)
	}
}

// A deferred coverage cell takes its reason from the rows of its own context only (#690): the base row of the same fixture name
// settles the base cell, and not the combo cell.
func TestDeferredCellTakesReasonFromOwnContext(t *testing.T) {
	g := fakeGit{log: map[string][]Commit{"truth/go/f.flow.jsonl": {mergeCommit("m", 7, "fix: x")}}}
	row := Change{Kind: "flow", Lang: "go", Fixture: "f", Key: "go/f/y", Class: Verdict}
	cell := Change{Kind: "coverage", Lang: "go", Fixture: "f", Key: "go-f", Class: Verdict}
	combo := Change{Kind: "coverage", Lang: "go", Fixture: "f", Ctx: "ref", Key: "go-f@ref", Class: Verdict}
	cs := []Change{row, cell, combo}
	if err := Classify(cs, Context{Old: flowTree(t, base), Git: g}); err != nil {
		t.Fatal(err)
	}
	if cs[1].Reason != TemplateFix || cs[1].PR != 7 {
		t.Errorf("base cell: %s #%d, want %s #7", cs[1].Reason, cs[1].PR, TemplateFix)
	}
	if cs[2].Reason != Unknown {
		t.Errorf("combo cell: %s, want unknown (no row of its own context)", cs[2].Reason)
	}
}

// A commit with an empty body (GitHub's merge commit of a pull request, or a squash with no message) is
// still read by ExecGitLog.Log.
func TestExecGitLogEmptyBody(t *testing.T) {
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=x", "-c", "user.email=x@x", "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	run("init", "-q")
	run("commit", "-q", "--allow-empty", "-m", "base")
	if err := os.WriteFile(dir+"/f", []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", "f")
	run("commit", "-q", "-m", "fix: only a subject")
	cs, err := ExecGitLog{Dir: dir}.Log("HEAD~1", "HEAD", "f")
	if err != nil || len(cs) != 1 || cs[0].Subject != "fix: only a subject" {
		t.Fatalf("%+v %v", cs, err)
	}
}

// The rows of a scale program belong to the pull request that changed their file, so an entry of
// release/reasons.json that names a PR matches only that change.
func TestPerfRowsAreTiedToTheirPR(t *testing.T) {
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=x", "-c", "user.email=x@x", "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	prog := filepath.Join(dir, "perf", "go", "wrap", "n3")
	if err := os.MkdirAll(prog, 0o755); err != nil {
		t.Fatal(err)
	}
	commit := func(tag, types, line, msg string) {
		t.Helper()
		for name, data := range map[string]string{
			"meta.json":  `{"types":` + types + "}\n",
			"flow.jsonl": `{"id":"a","sink":"u.go:` + line + `:1"}` + "\n",
		} {
			if err := os.WriteFile(filepath.Join(prog, name), []byte(data), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		run("add", "perf")
		run("commit", "-q", "-m", msg)
		run("tag", tag)
	}
	run("init", "-q", "-b", "main")
	commit("v0", "1", "1", "base")
	merge := func(tag, types, line, pr, title string) {
		t.Helper()
		run("checkout", "-q", "-b", tag+"-pr")
		commit(tag+"-head", types, line, title)
		run("checkout", "-q", "main")
		run("merge", "-q", "--no-ff", "-m", "Merge pull request #"+pr+" from x/y", "-m", title, tag+"-pr")
		run("tag", tag)
	}
	merge("v1", "2", "2", "7", "fix: one")
	merge("v2", "3", "3", "8", "feat: two")

	entry := []Override{{PR: 7, Kind: "perf-meta", Lang: "go", Fixture: "wrap/n3", Class: ToolchainUpdate}}
	for _, tc := range []struct {
		old, new   string
		pr         int
		meta, flow string
	}{
		{"v0", "v1", 7, ToolchainUpdate, TemplateFix},
		{"v1", "v2", 8, MethodChange, MethodChange},
	} {
		changes := []Change{
			{Kind: "perf-meta", Lang: "go", Fixture: "wrap/n3", Key: "go/wrap/n3", Class: Fields},
			{Kind: "perf-flow", Lang: "go", Fixture: "wrap/n3", Key: "go/wrap/n3/a", Class: Fields},
		}
		err := Classify(changes, Context{
			Old: GitTree{Ref: tc.old, Dir: dir}, New: GitTree{Ref: tc.new, Dir: dir},
			OldRef: tc.old, NewRef: tc.new, Git: ExecGitLog{Dir: dir}, Overrides: entry,
		})
		if err != nil {
			t.Fatal(err)
		}
		for i, want := range []string{tc.meta, tc.flow} {
			if c := changes[i]; c.PR != tc.pr || c.Reason != want {
				t.Errorf("%s..%s %s: %s #%d, want %s #%d", tc.old, tc.new, c.Kind, c.Reason, c.PR, want, tc.pr)
			}
		}
	}
}

// An added or removed scale program belongs to the pull request that changed its directory.
func TestAddedAndRemovedPerfProgramsAreTiedToTheirPR(t *testing.T) {
	g := fakeGit{log: map[string][]Commit{
		"perf/go/wrap/n3":  {mergeCommit("a", 7, "feat: add")},
		"perf/go/wrap/n12": {mergeCommit("r", 8, "fix: remove")},
	}}
	for _, tc := range []struct {
		c    Change
		pr   int
		want string
	}{
		{Change{Kind: "perf", Lang: "go", Fixture: "wrap/n3", Key: "go/wrap/n3", Class: Added}, 7, NewProgram},
		{Change{Kind: "perf", Lang: "go", Fixture: "wrap/n12", Key: "go/wrap/n12", Class: Removed}, 8, TemplateFix},
	} {
		if got := classify(t, tc.c, Context{Git: g}); got.PR != tc.pr || got.Reason != tc.want {
			t.Errorf("%s: %s #%d, want %s #%d", tc.c.Class, got.Reason, got.PR, tc.want, tc.pr)
		}
	}
}
