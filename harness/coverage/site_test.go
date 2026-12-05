package coverage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestColor(t *testing.T) {
	for _, tc := range []struct {
		c    Counts
		want string
	}{
		{Counts{Template: 10, Total: 12, NA: 2}, "brightgreen"},
		{Counts{Template: 10, Total: 14, NA: 1, Lexical: 1, Structural: 2}, "brightgreen"},
		{Counts{Template: 8, Total: 10}, "green"},
		{Counts{Template: 5, Total: 10}, "yellow"},
		{Counts{Template: 3, Total: 10}, "orange"},
		{Counts{Template: 1, Total: 10}, "red"},
		{Counts{}, "lightgrey"},
	} {
		if got := color(tc.c); got != tc.want {
			t.Errorf("color(%+v) = %s, want %s", tc.c, got, tc.want)
		}
	}
}

func TestBadges(t *testing.T) {
	sum := Summary{Categories: []Category{{ID: "go", Grammar: Counts{Template: 40, Todo: 37, NA: 1, Total: 78}, Trap: Counts{Total: 0}}}}
	b := Badges(sum)
	if len(b) != 1 || b["go"].Message != "40/77 template, 37 todo" || b["go"].SchemaVersion != 1 {
		t.Errorf("badges = %+v", b)
	}
	sum.Categories[0].Groups = []Group{{"statements", Counts{Template: 1, Todo: 1, Total: 2}}}
	if got := Badges(sum)["go-statements"]; got.Label != "go statements" || got.Message != "1/2 template, 1 todo" {
		t.Errorf("group badge = %+v", got)
	}
	sum.Categories[0].Trap = Counts{Template: 1, Todo: 1, Total: 2}
	if _, ok := Badges(sum)["go-traps"]; !ok {
		t.Error("no trap badge")
	}
}

func TestHTML(t *testing.T) {
	got := string(HTML([]byte("# T\n\ntext `a<b`\n\n| k | v |\n|---|---|\n| x | <y> |\n")))
	for _, w := range []string{"<h1>T</h1>", "<code>a&lt;b</code>", "<th>k</th>", "<td>&lt;y&gt;</td>", "</tbody></table>"} {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q in %s", w, got)
		}
	}
}

func TestWriteSite(t *testing.T) {
	dir := t.TempDir()
	if err := WriteSite("../..", dir); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"index.html", "COVERAGE.md", "coverage.json", "badges/go.json"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Error(err)
		}
	}
}

func TestHTMLParagraphsAndPipes(t *testing.T) {
	got := string(HTML([]byte("one\ntwo `x`\n\nthree\n\n| k | v |\n|---|---|\n| a\\|b | c |\n")))
	for _, w := range []string{"<p>one two <code>x</code></p>", "<p>three</p>", "<td>a|b</td><td>c</td>"} {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q in %s", w, got)
		}
	}
}
