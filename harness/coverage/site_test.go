package coverage

import (
	"os"
	"path/filepath"
	"regexp"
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
	if len(b) != 1 || b["go"].Message != "40/77" || b["go"].SchemaVersion != 1 {
		t.Errorf("badges = %+v", b)
	}
	sum.Categories[0].Groups = []Group{{"statements", Counts{Template: 1, Todo: 1, Total: 2}}}
	if got := Badges(sum)["go-statements"]; got.Label != "statements" || got.Message != "1/2" {
		t.Errorf("group badge = %+v", got)
	}
	sum.Categories[0].Trap = Counts{Template: 1, Todo: 1, Total: 2}
	if _, ok := Badges(sum)["go-traps"]; !ok {
		t.Error("no trap badge")
	}
}

func TestMsg(t *testing.T) {
	c := Counts{Template: 80, Nondeterministic: 4, Todo: 3, NA: 2, Total: 89}
	if got := msg(c); got != "84/87" {
		t.Errorf("msg = %q, want 84/87", got)
	}
}

// Every badge the README links to must be one Badges produces, so a cell cannot point at a missing endpoint.
func TestReadmeBadgesExist(t *testing.T) {
	sum, err := BuildSummary("../..")
	if err != nil {
		t.Fatal(err)
	}
	have := Badges(sum)
	md, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	links := regexp.MustCompile(`badges%2F([a-z-]+)\.json`).FindAllStringSubmatch(string(md), -1)
	if len(links) == 0 {
		t.Fatal("README links to no badge")
	}
	for _, m := range links {
		if _, ok := have[m[1]]; !ok {
			t.Errorf("README links to badges/%s.json, which Badges does not produce", m[1])
		}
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
