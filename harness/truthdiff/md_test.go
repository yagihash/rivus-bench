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

// v0.4.0 -> v0.5.0 of docs/G12-PLAN.md §3.4: 116 Dart calls rows added.
func TestMarkdownV040V050(t *testing.T) {
	r := Report{
		Old: "v0.4.0", New: "v0.5.0",
		Kinds:      []string{"flow", "calls", "cfg", "lists", "coverage"},
		Toolchains: map[string]string{"go": "go1.27.4", "dart": "Dart 3.14.1 (stable)", "rust": "rustc 1.100.0"},
	}
	for i := 0; i < 116; i++ {
		r.Changes = append(r.Changes, Change{Kind: "calls", Class: Added, Lang: "dart", Fixture: fmt.Sprintf("fx%02d", i%48),
			Key: fmt.Sprintf("fixture.dart:%d:12 -> fixture.dart:9:3 Box", i), Reason: "method-change", PR: 407})
	}
	got := md(t, r)
	const path = "testdata/v0.4.0-v0.5.0.md"
	if os.Getenv("UPDATE_GOLDEN") != "" {
		os.WriteFile(path, []byte(got), 0o644)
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
