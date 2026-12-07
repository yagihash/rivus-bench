package truthdiff

import "testing"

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
		{"squash trailer", git(Commit{"s", "feat: y", "Truth-Reason: new-variant\n"}), 0, NewVariant},
		{"untouched path", fakeGit{}, 0, Unknown},
	} {
		got := classify(t, onFixture, Context{Git: tc.g})
		if got.Reason != tc.want || got.PR != tc.pr {
			t.Errorf("%s: %s #%d, want %s #%d", tc.name, got.Reason, got.PR, tc.want, tc.pr)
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
