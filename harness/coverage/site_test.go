package coverage

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/table"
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
	// And the reverse: every badge with something to count is linked (the "other" ones are left out).
	linked := map[string]bool{}
	for _, m := range links {
		linked[m[1]] = true
	}
	for name, b := range have {
		if strings.HasSuffix(name, "-other") || b.Message == "0/0" || linked[name] {
			continue
		}
		t.Errorf("badge %s (%s) is not linked from the README", name, b.Message)
	}
}

func TestWriteSite(t *testing.T) {
	dir := t.TempDir()
	if err := WriteSite("../..", dir); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"index.html", "site.css", "COVERAGE.md", "coverage.json", "badges/go.json"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Error(err)
		}
	}
}

func testSummary() Summary {
	return Summary{Categories: []Category{
		{ID: "go", Title: "Go", Rows: []RowInfo{
			{Kind: "IfStmt", Variant: "-", Category: "statements", Source: "grammar", State: "template", Fixture: "ifstmt", Truth: []string{"ifstmt.cfg.jsonl"}, Flow: "yes", ID: "go-ifstmt"},
			{Kind: "Odd", Variant: "a|b", Category: "other", Source: "grammar", State: "n/a", NAKind: "judged", Reason: "x <b>|</b> y q \"z\"", Flow: "n/a", ID: "go-odd--a-b"},
			{Kind: "Sel", Variant: "-", Category: "other", Source: "grammar", State: "nondeterministic", Fixture: "sel", Flow: "nondeterministic", ID: "go-sel"},
		}},
		{ID: "dart", Title: "Dart", Rows: []RowInfo{{Kind: "Block", Variant: "-", Category: "statements", Source: "grammar", State: "todo", Flow: "todo", ID: "dart-block"}}},
		{ID: "rust", Title: "Rust"},
	}}
}

func TestHTMLRows(t *testing.T) {
	b, err := HTML(testSummary())
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	for _, w := range []string{
		`id="go-ifstmt"`, `id="go-odd--a-b"`, `id="dart-block"`,
		`href="https://github.com/yagihash/rivus-bench/tree/main/fixtures/go/ifstmt"`,
		`href="https://github.com/yagihash/rivus-bench/blob/main/truth/go/ifstmt.cfg.jsonl"`,
		`class="state nondeterministic"`, `class="state na-judged"`, `class="state todo"`,
		"truth for what the language decides", "not written yet",
		"x &lt;b&gt;|&lt;/b&gt; y q &#34;z&#34;", // a reason with < and | is escaped, and shown in full
	} {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q", w)
		}
	}
	if strings.Contains(got, "<b>") {
		t.Error("a reason was not escaped")
	}
}

// The data behind the site: every row of every language has a unique anchor, and the
// order is category, kind, variant.
func TestRowInfos(t *testing.T) {
	sum, err := BuildSummary("../..")
	if err != nil {
		t.Fatal(err)
	}
	if len(sum.Categories) != 3 {
		t.Fatalf("%d languages", len(sum.Categories))
	}
	seen := map[string]bool{}
	for _, c := range sum.Categories {
		n := 0
		for _, r := range c.Rows {
			if seen[r.ID] {
				t.Errorf("duplicate row id %s", r.ID)
			}
			seen[r.ID] = true
			if r.State == "n/a" && (r.NAKind == "" || r.Reason == "") {
				t.Errorf("%s: n/a without kind or reason", r.ID)
			}
			if r.Fixture != "" && len(r.Truth) == 0 {
				t.Errorf("%s: fixture without truth", r.ID)
			}
			for _, f := range r.Truth {
				if strings.HasSuffix(f, ".inputs") {
					t.Errorf("%s: input hash file %s listed as truth", r.ID, f)
				}
			}
			n++
		}
		if want := c.Grammar.Total + c.Trap.Total; n != want {
			t.Errorf("%s: %d rows, counts say %d", c.ID, n, want)
		}
	}
}

var hrefRe = regexp.MustCompile(`<a class="cell [^"]*" href="#([^"]+)"`)
var rowIDRe = regexp.MustCompile(`<tr id="([^"]+)"`)
var stdRowRe = regexp.MustCompile(`^(go|dart|rust)-std-`)

// One cell per table row, and each cell links to the id of its row.
func TestGridCellsMatchRows(t *testing.T) {
	for name, sum := range map[string]Summary{"fixture": testSummary(), "repo": mustSummary(t)} {
		b, err := HTML(sum)
		if err != nil {
			t.Fatal(err)
		}
		cells, rows := map[string]int{}, map[string]bool{}
		for _, m := range hrefRe.FindAllStringSubmatch(string(b), -1) {
			cells[m[1]]++
		}
		for _, m := range rowIDRe.FindAllStringSubmatch(string(b), -1) {
			if !strings.Contains(m[1], "-prog-") && !stdRowRe.MatchString(m[1]) { // the rows of the programs (G15) and stdlib (G16) tables are not cells of the grid
				rows[m[1]] = true
			}
		}
		if len(rows) == 0 || len(cells) != len(rows) {
			t.Errorf("%s: %d cells, %d rows", name, len(cells), len(rows))
		}
		for id, n := range cells {
			if n != 1 || !rows[id] {
				t.Errorf("%s: cell %s: %d times, row exists %v", name, id, n, rows[id])
			}
		}
	}
}

func mustSummary(t *testing.T) Summary {
	sum, err := BuildSummary("../..")
	if err != nil {
		t.Fatal(err)
	}
	return sum
}

// The n/a kinds and the nondeterministic rows look different, by class (a pattern in the CSS).
func TestStatesTold(t *testing.T) {
	sum := testSummary()
	sum.Categories[0].Rows = append(sum.Categories[0].Rows,
		RowInfo{Kind: "S", Variant: "-", Category: "other", Source: "grammar", State: "n/a", NAKind: "structural", Reason: "r", Flow: "n/a", ID: "go-s"},
		RowInfo{Kind: "L", Variant: "-", Category: "other", Source: "grammar", State: "n/a", NAKind: "lexical", Reason: "r", Flow: "n/a", ID: "go-l"})
	b, err := HTML(sum)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []string{"template", "nondeterministic", "todo", "na-judged", "na-structural", "na-lexical"} {
		if !strings.Contains(string(b), `<a class="cell `+c+`"`) {
			t.Errorf("no cell of state %s", c)
		}
		if !strings.Contains(string(siteCSS), ".cell."+c) {
			t.Errorf("no style for %s", c)
		}
	}
}

func TestFlowLine(t *testing.T) {
	l := LangView{Flow: FlowCounts{With: 3, Without: 7, Reasons: map[string]int{"n/a": 4, "todo": 1, "no-value": 2}}}
	if got, want := l.FlowLine(), "4 n/a rows, 2 no value moves, 1 not written yet"; got != want {
		t.Errorf("FlowLine = %q, want %q", got, want)
	}
}

// The page works without JavaScript (every row is in the HTML, the filters start hidden), loads nothing
// from outside the repository, and escapes the data.
func TestPageStatic(t *testing.T) {
	b, err := HTML(testSummary())
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	if !strings.Contains(got, "x &lt;b&gt;|&lt;/b&gt; y q &#34;z&#34;") || strings.Contains(got, "<b>") {
		t.Error("a reason with <, \" and | is not escaped")
	}
	// Go has two categories; Go and Dart have rows, Rust has none: one tab stop per grid with cells.
	if g := len(regexp.MustCompile(`<a class="cell [^>]*tabindex="0"`).FindAllString(got, -1)); g != 2 {
		t.Errorf("want one tabindex=0 per grid with cells (2), got %d", g)
	}
	for _, w := range []string{`id="filters" class="filters" hidden`, `prefers-reduced-motion`} {
		if !strings.Contains(got+string(siteCSS), w) {
			t.Errorf("missing %q", w)
		}
	}
	for _, m := range regexp.MustCompile(`(?:src|href)="(https?://[^"]+)"`).FindAllStringSubmatch(got, -1) {
		if !strings.HasPrefix(m[1], repoURL) {
			t.Errorf("external request to %s", m[1])
		}
	}
}

func TestFlowWordsComplete(t *testing.T) {
	for _, r := range table.FlowReasons {
		if flowWords[r] == "" {
			t.Errorf("flowWords has no entry for %q", r)
		}
	}
}

func TestCategoryCounts(t *testing.T) {
	b, err := HTML(testSummary())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `<span class="catcount">1 fixture, 0 language-decided, 0 todo, 0 n/a</span>`) {
		t.Error("no per-category counts")
	}
}

func TestRetHeadingGuarded(t *testing.T) {
	b, err := HTML(testSummary())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "Contexts, return direction (G14)") {
		t.Error("the G14 heading is printed with no return matrix")
	}
	sum := testSummary()
	sum.CombosRet = map[string]*ComboLang{"go": {Contexts: []string{"call"}, Rows: []ComboRow{{ID: "go-x@call:ret", State: "todo"}}}}
	b, err = HTML(sum)
	if err != nil || !strings.Contains(string(b), "Contexts, return direction (G14)") {
		t.Errorf("the G14 heading is missing with a return matrix: %v", err)
	}
}

// A language whose return matrix has no rows still shows its section, with the contexts not built.
func TestRetSectionNotBuilt(t *testing.T) {
	sum := testSummary()
	sum.CombosRet = map[string]*ComboLang{"rust": {Contexts: []string{}, NotBuilt: []string{"call", "iface"}}}
	b, err := HTML(sum)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{"Contexts, return direction (G14)", `id="combos-ret-rust"`, "Contexts not built yet (no return template): call, iface."} {
		if !strings.Contains(string(b), w) {
			t.Errorf("missing %q", w)
		}
	}
}
