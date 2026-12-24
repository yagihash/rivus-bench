package truthdiff

import (
	"bytes"
	"os/exec"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/testtool"
)

func diffOne(t *testing.T, kind, file, o, n string) []Change {
	t.Helper()
	cs, err := Diff(tree(t, map[string]string{file: o}), tree(t, map[string]string{file: n}), []string{kind})
	if err != nil {
		t.Fatal(err)
	}
	return cs
}

func TestCompareTyped(t *testing.T) {
	row := func(v string) string {
		return `{"fixture":"f","flow":true,"id":"a","sink":"x:1:1","source":"x:2:1","type":"int","extra":` + v + "}\n"
	}
	f := "truth/go/f.flow.jsonl"
	for _, p := range [][2]string{{"1", `"1"`}, {"null", "1"}} {
		if cs := diffOne(t, "flow", f, row(p[0]), row(p[1])); len(cs) != 1 || cs[0].Class != Fields {
			t.Errorf("%v: %+v", p, cs)
		}
	}
	// null and an absent field differ.
	absent := `{"fixture":"f","flow":true,"id":"a","sink":"x:1:1","source":"x:2:1","type":"int"}` + "\n"
	if cs := diffOne(t, "flow", f, absent, row("null")); len(cs) != 1 {
		t.Errorf("null vs absent: %+v", cs)
	}
	if cs := diffOne(t, "flow", f, row("1"), row("1")); len(cs) != 0 {
		t.Errorf("equal: %+v", cs)
	}
}

func TestFlowEmptyID(t *testing.T) {
	_, err := Diff(tree(t, map[string]string{"truth/go/f.flow.jsonl": `{"fixture":"f","flow":true,"sink":"a:1:1","source":"a:2:1"}` + "\n"}),
		tree(t, map[string]string{}), []string{"flow"})
	if err == nil || !strings.Contains(err.Error(), "without id") {
		t.Fatalf("got %v", err)
	}
}

func TestCfgChoicesMoved(t *testing.T) {
	line := func(fn, site string) string {
		return `{"choices":[{"possible":[1,2],"site":"` + site + `"}],"fixture":"f","func":"` + fn + `","runs":` + r1 + `,"scope":"func"}` + "\n"
	}
	cs := diffOne(t, "cfg", "truth/go/f.cfg.jsonl", line("fixture.go:9:6 fixture", "fixture.go:16:2"), line("fixture.go:12:6 fixture", "fixture.go:19:2"))
	if len(cs) != 1 || cs[0].Class != Moved {
		t.Fatalf("%+v", cs)
	}
	// A change of the possible marks is still a change of fields.
	other := strings.Replace(line("fixture.go:9:6 fixture", "fixture.go:16:2"), "[1,2]", "[1,3]", 1)
	cs = diffOne(t, "cfg", "truth/go/f.cfg.jsonl", line("fixture.go:9:6 fixture", "fixture.go:16:2"), other)
	if len(cs) != 1 || cs[0].Class != Fields {
		t.Fatalf("%+v", cs)
	}
}

func TestCfgModesIgnoreD(t *testing.T) {
	line := func(d string) string {
		return `{"fixture":"f","func":"fixture.dart:3:6 fixture","modes":{"asserts":[{"d":` + d + `,"end":"return","marks":[1]}]},"runs":` + r1 + `,"scope":"run"}` + "\n"
	}
	f := "truth/dart/f.cfg.jsonl"
	if cs := diffOne(t, "cfg", f, line("[[true]]"), line("[[false]]")); len(cs) != 0 {
		t.Fatalf("d must be ignored: %+v", cs)
	}
	changed := strings.Replace(line("[[true]]"), `"marks":[1]`, `"marks":[1,2]`, 1)
	if cs := diffOne(t, "cfg", f, line("[[true]]"), changed); len(cs) != 1 || cs[0].Class != Fields {
		t.Fatalf("%+v", cs)
	}
}

func TestCallsStmtMoved(t *testing.T) {
	o := callRowText("fixture.go:10:2", "fixture.go:5:6 g", `,"stmt":"fixture.go:10:2"`)
	n := callRowText("fixture.go:10:2", "fixture.go:5:6 g", `,"stmt":"fixture.go:9:2"`)
	cs := callsDiff(t, callsTree(t, o), callsTree(t, n))
	if len(cs) != 1 || cs[0].Class != Moved || cs[0].Old["stmt"] == cs[0].New["stmt"] {
		t.Fatalf("%+v", cs)
	}
}

func TestCallsMovedAndFields(t *testing.T) {
	o := callRowText("fixture.go:10:2", "fixture.go:5:6 g", `,"derived":"static"`)
	n := callRowText("fixture.go:13:2", "fixture.go:5:6 g", `,"derived":"dynamic"`)
	cs := callsDiff(t, callsTree(t, o), callsTree(t, n))
	if len(cs) != 1 || cs[0].Class != Fields {
		t.Fatalf("%+v", cs)
	}
	c := cs[0]
	if c.Old["site"] == c.New["site"] || c.Old["derived"] == c.New["derived"] {
		t.Errorf("both the move and the field must show: %+v", c)
	}
	if _, ok := c.Old["callee"]; ok {
		t.Errorf("an equal position field must not show: %+v", c)
	}
}

func TestBodilessKeyHasLang(t *testing.T) {
	rows := `[{"col":1,"fixture":"f","kind":"k","line":3,"name":"n","type":"t"}]`
	rs, err := readLists(tree(t, map[string]string{"truth/dart/_bodiless_ctors.json": rows}))
	if err != nil || len(rs) != 1 || !strings.HasPrefix(rs[0].Key, "dart/") {
		t.Fatalf("%+v %v", rs, err)
	}
}

func TestDirTreeMatchesGitTree(t *testing.T) {
	root := "../.."
	if out, err := exec.Command("git", "-C", root, "rev-parse", "HEAD").Output(); err != nil || len(out) == 0 {
		testtool.Unavailable(t, "git rev-parse HEAD: %q, %v", out, err)
	}
	if out, _ := exec.Command("git", "-C", root, "status", "--porcelain", "--", "truth", "perf").Output(); len(out) > 0 {
		t.Skip("truth or perf has uncommitted changes")
	}
	cs, err := Diff(onlyLang{GitTree{Ref: "HEAD", Dir: root}, "go"}, onlyLang{DirTree{Root: root}, "go"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(cs) != 0 {
		t.Fatalf("%d changes, first %+v", len(cs), cs[0])
	}
	fs, err := DirTree{root}.Files("truth/go/")
	if err != nil || len(fs) == 0 {
		t.Fatalf("prefix walk: %d %v", len(fs), err)
	}
	for _, f := range fs {
		if !strings.HasPrefix(f.Path, "truth/go/") {
			t.Fatalf("outside prefix: %s", f.Path)
		}
	}
}

func TestToolchainLineOneSided(t *testing.T) {
	r := Report{Kinds: []string{"calls"}, OldToolchains: map[string]ToolchainInfo{}, NewToolchains: map[string]ToolchainInfo{"rust": {"rustc 1.100.0", "1.100"}},
		Changes: []Change{{Kind: "calls", Class: Added, Lang: "rust", Fixture: "f", Key: "k"}}}
	var b strings.Builder
	if err := WriteMarkdown(&b, r); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "rust (none) -> rustc 1.100.0 (1.100)") {
		t.Errorf("one-sided toolchain:\n%s", b.String())
	}
}

func TestJSONGroupPRs(t *testing.T) {
	r := Report{Kinds: []string{"calls"}, Changes: []Change{
		{Kind: "calls", Class: Fields, Lang: "go", Fixture: "f", Key: "a", Reason: ToolchainUpdate, PRs: []PRRef{{7, "feat: x"}}},
		{Kind: "calls", Class: Fields, Lang: "go", Fixture: "f", Key: "b", Reason: ToolchainUpdate, PRs: []PRRef{{7, "feat: x"}}}}}
	var b bytes.Buffer
	if err := WriteJSON(&b, r); err != nil {
		t.Fatal(err)
	}
	if got := b.String(); strings.Count(got, `"number": 7`) != 1 || !strings.Contains(got, `"prs"`) {
		t.Errorf("prs in group:\n%s", got)
	}
}
