package truthdiff

import (
	"bytes"
	"strings"
	"testing"
)

func TestDigestStableAndPositionFree(t *testing.T) {
	d := func(content string) string {
		m, err := Digests(flowTree(t, content), []string{"flow"})
		if err != nil {
			t.Fatal(err)
		}
		return m["flow"]
	}
	a := d(base)
	if len(a) != 64 || a != d(base) {
		t.Fatalf("digest not stable: %q", a)
	}
	moved := strings.Replace(base, "fixture.go:5:1", "fixture.go:9:1", 1)
	if d(moved) != a {
		t.Error("a moved position changed the digest")
	}
	if d(strings.Replace(base, `"implicit":false`, `"implicit":true`, 1)) == a {
		t.Error("a changed verdict kept the digest")
	}
	other := strings.Replace(base, `"id":"x"`, `"id":"y"`, 1)
	if d(base+other) != d(other+base) || d(base+other) == a {
		t.Error("order matters, or an added row kept the digest")
	}
}

func TestWriteDigests(t *testing.T) {
	var b bytes.Buffer
	if err := WriteDigests(&b, "v1", map[string]string{"flow": "ab", "calls": "cd"}, false); err != nil {
		t.Fatal(err)
	}
	if want := "Digests of v1:\n\n| kind | sha256 |\n|---|---|\n| calls | cd |\n| flow | ab |\n"; b.String() != want {
		t.Errorf("got %q", b.String())
	}
	b.Reset()
	if err := WriteDigests(&b, "v1", map[string]string{"flow": "ab"}, true); err != nil || !strings.Contains(b.String(), `"flow": "ab"`) {
		t.Errorf("json: %v %s", err, b.String())
	}
}

func TestMarkdownCountTable(t *testing.T) {
	r := Report{Old: "a", New: "b", Kinds: []string{"flow", "calls"},
		Digests: map[string]string{"flow": "0123456789abcdef", "calls": "fedcba9876543210"},
		Changes: []Change{
			{Kind: "flow", Class: Added}, {Kind: "flow", Class: Added}, {Kind: "flow", Class: Removed},
			{Kind: "flow", Class: Moved}, {Kind: "calls", Class: Verdict}, {Kind: "calls", Class: Fields}}}
	got := md(t, r)
	for _, w := range []string{
		"| kind | added | removed | moved | verdict | fields | reason | digest of new |",
		"| flow | 2 | 1 | 1 | 0 | 0 |  | 0123456789ab |",
		"| calls | 0 | 0 | 0 | 1 | 1 |  | fedcba987654 |",
		"Rows added only: a baseline can be extended.",
	} {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q in:\n%s", w, got)
		}
	}
}
