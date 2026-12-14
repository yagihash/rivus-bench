package truthdiff

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"
)

func md(t *testing.T, r Report) string {
	t.Helper()
	var b bytes.Buffer
	if err := WriteMarkdown(&b, r); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestMarkdownEmpty(t *testing.T) {
	if got := md(t, Report{Old: "a", New: "b"}); got != "no truth change\n" {
		t.Errorf("got %q", got)
	}
}

var tcs = map[string]ToolchainInfo{"go": {"go1.27.4", "go1.27"}, "dart": {"Dart 3.14.1 (stable)", "3.14"}, "rust": {"rustc 1.100.0", "1.100"}}

// v0.4.0 -> v0.5.0: 116 Dart calls rows added.
func TestMarkdownV040V050(t *testing.T) {
	r := Report{
		Old: "v0.4.0", New: "v0.5.0",
		Kinds:         []string{"flow", "calls", "cfg", "lists", "coverage"},
		Toolchains:    map[string]string{"go": "go1.27.4", "dart": "Dart 3.14.1 (stable)", "rust": "rustc 1.100.0"},
		OldToolchains: tcs, NewToolchains: tcs,
	}
	for i := 0; i < 116; i++ {
		r.Changes = append(r.Changes, Change{Kind: "calls", Class: Added, Lang: "dart", Fixture: fmt.Sprintf("fx%02d", i%48),
			Key: fmt.Sprintf("fixture.dart:%d:12 -> fixture.dart:9:3 Box", i), Reason: "method-change", PR: 407})
	}
	got := md(t, r)
	const path = "testdata/v0.4.0-v0.5.0.md"
	if os.Getenv("UPDATE_GOLDEN") != "" {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("differs from %s (UPDATE_GOLDEN=1 rewrites it):\n%s", path, got)
	}
}

func TestMarkdownLongGroupStaysShort(t *testing.T) {
	r := Report{Old: "v0.2.0", New: "v0.3.0", Kinds: []string{"flow"},
		NewFields: []NewField{{Kind: "flow", Field: "type", Value: "int", Rows: 1721}}}
	for i := 0; i < 888; i++ {
		r.Changes = append(r.Changes, Change{Kind: "flow", Class: Moved, Lang: "go", Fixture: fmt.Sprintf("f%d", i%20),
			Key: fmt.Sprintf("id%d", i), Reason: "positions", Ambiguous: true})
	}
	got := md(t, r)
	if n := strings.Count(got, "\n"); n > 60 {
		t.Errorf("%d lines for one group of 888 rows", n)
	}
	for _, w := range []string{"878 more rows", "<details>", "AMBIGUOUS", "New field `type` on 1721 flow rows"} {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q in:\n%s", w, got)
		}
	}
}

func TestMarkdownUnknownCount(t *testing.T) {
	r := Report{Kinds: []string{"flow"}, Changes: []Change{
		{Kind: "flow", Class: Verdict, Lang: "go", Fixture: "f", Key: "k", Old: map[string]any{"flow": true}, New: map[string]any{"flow": false}, Reason: "unknown"}}}
	got := md(t, r)
	for _, w := range []string{"Unknown reasons: 1 rows", "flow: true -> false"} {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q in:\n%s", w, got)
		}
	}
}

func TestMarkdownLayout(t *testing.T) {
	r := Report{Kinds: []string{"calls"}, OldToolchains: tcs, NewToolchains: tcs, Changes: []Change{
		{Kind: "calls", Class: Added, Lang: "dart", Fixture: "a", Key: "k1", Reason: "unknown",
			PRs: []PRRef{{321, "chore: x"}, {300, "feat: y"}}},
		{Kind: "calls", Class: Added, Lang: "dart", Fixture: "b", Key: "k2", Reason: "unknown"}}}
	got := md(t, r)
	for _, w := range []string{"Toolchains: unchanged (go1.27.4, ", "dart: 2 rows in 2 fixtures", "unknown (#321 chore: x; #300 feat: y)"} {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q in:\n%s", w, got)
		}
	}
	if strings.Index(got, "Totals:") > strings.Index(got, "| kind") {
		t.Errorf("Totals after the table:\n%s", got)
	}
	n := tcs["go"]
	n.LangVersion = "go1.28"
	r.NewToolchains = map[string]ToolchainInfo{"go": n, "dart": tcs["dart"], "rust": tcs["rust"]}
	if got := md(t, r); !strings.Contains(got, "Toolchains changed: go go1.27.4 (go1.27) -> go1.27.4 (go1.28)") {
		t.Errorf("lang_version change:\n%s", got)
	}
}

func TestMarkdownBudget(t *testing.T) {
	r := Report{Old: "v1", New: "v2", Kinds: []string{"flow", "calls"}}
	for i := 0; i < 400; i++ {
		r.Changes = append(r.Changes, Change{Kind: "flow", Class: Added, Lang: "go", Fixture: fmt.Sprintf("f%d", i), Key: fmt.Sprintf("fkey-%d", i), Reason: "new-syntax", PR: 1})
	}
	for i := 0; i < 30; i++ {
		r.Changes = append(r.Changes, Change{Kind: "calls", Class: Added, Lang: "dart", Fixture: fmt.Sprintf("f%d", i), Key: fmt.Sprintf("ckey-%d", i), Reason: "method-change", PR: 2})
	}
	full := md(t, r)
	var b bytes.Buffer
	if err := WriteMarkdownBudget(&b, r, 0, "x"); err != nil || b.String() != full {
		t.Errorf("no budget must equal WriteMarkdown (err %v)", err)
	}
	b.Reset()
	max := len(full) - 500
	if err := WriteMarkdownBudget(&b, r, max, "run x"); err != nil {
		t.Fatal(err)
	}
	got := b.String()
	if len(got) > max {
		t.Errorf("%d bytes over the budget %d", len(got), max)
	}
	// The largest group (flow) is trimmed, the small one keeps its rows.
	for _, w := range []string{"400 rows left out", "Full report: run x", "go: 400 rows in 400 fixtures", "| flow | 400 |", "ckey-0"} {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q in:\n%s", w, got)
		}
	}
	if strings.Contains(got, "fkey-5") || strings.Count(got, "left out") != 1 {
		t.Errorf("only the largest group is trimmed:\n%s", got)
	}
	b.Reset()
	if err := WriteMarkdownBudget(&b, r, 1, ""); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "harness truth-diff -old v1 -new v2") || strings.Count(b.String(), "left out") != 2 {
		t.Errorf("default note / all trimmed:\n%s", b.String())
	}
}
