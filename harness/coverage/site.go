package coverage

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/yagihash/rivus-bench/harness/combos"
)

// Badge is a shields.io endpoint JSON (https://shields.io/badges/endpoint-badge).
type Badge struct {
	SchemaVersion int    `json:"schemaVersion"`
	Label         string `json:"label"`
	Message       string `json:"message"`
	Color         string `json:"color"`
}

// Color thresholds: the share of the countable rows (all but n/a) that have a template.
// All done is brightgreen; otherwise >= 75% green, >= 50% yellow, >= 25% orange, else red.
func color(c Counts) string {
	n := c.countable()
	switch {
	case n <= 0:
		return "lightgrey"
	case c.Template+c.Nondeterministic == n:
		return "brightgreen"
	case (c.Template+c.Nondeterministic)*4 >= n*3:
		return "green"
	case (c.Template+c.Nondeterministic)*2 >= n:
		return "yellow"
	case (c.Template+c.Nondeterministic)*4 >= n:
		return "orange"
	}
	return "red"
}

// Badges returns the badges by file name (without .json): "<lang>" for the grammar rows of a language,
// "<lang>-<category>" for each syntax category of it, and "<lang>-traps" when it has trap rows.
func Badges(sum Summary) map[string]Badge {
	out := map[string]Badge{}
	for _, c := range sum.Categories {
		out[c.ID] = badge("all", c.Grammar)
		for _, g := range c.Groups {
			out[c.ID+"-"+g.ID] = badge(g.ID, g.Counts)
		}
		if c.Trap.Total > 0 {
			out[c.ID+"-traps"] = badge("traps", c.Trap)
		}
	}
	return out
}

// msg is "done/total": rows with a template (deterministic or not) over the countable rows.
// The full breakdown (nondeterministic, todo) stays on the coverage page.
func msg(c Counts) string {
	return fmt.Sprintf("%d/%d", c.Template+c.Nondeterministic, c.countable())
}

func badge(label string, c Counts) Badge {
	return Badge{1, label, msg(c), color(c)}
}

const repoURL = "https://github.com/yagihash/rivus-bench"

//go:embed site/index.html.tmpl
var pageTmpl string

//go:embed site/site.css
var siteCSS []byte

// LangView is one language of the page.
type LangView struct {
	ID, Title string
	Rows      []RowInfo
	Cats      []CatView // the rows by category, in order
	Done, Of  int       // grammar rows with truth, of the rows that are not n/a
	NA        int       // grammar rows that are n/a
	TrapDone  int       // trap rows with truth, of TrapOf (the rows that are not n/a)
	TrapOf    int
	Flow      FlowCounts
	Combos    *ComboLang // the matrix of the Contexts (G13) panel; nil when the language has none
	CombosRet *ComboLang // the return-direction matrix (G14); nil when the language has none
}

// ProgView is the programs of one language.
type ProgView struct {
	ID, Title string
	Rows      []ProgRow
}

// StdView is the stdlib matrix of one language.
type StdView struct {
	ID, Title string
	Lang      *StdLang
}

// CatView is the run of cells of one category.
type CatView struct {
	Name                       string
	Template, Nondet, Todo, NA int
	Rows                       []RowInfo
}

// flowWords says each flow reason (table.FlowReasons) in words for the page.
var flowWords = map[string]string{
	"n/a":              "n/a rows",
	"no-value":         "no value moves",
	"same-path":        "same path as another row",
	"nondeterministic": "order the language does not decide",
	"trap":             "trap rows shown by other fixtures",
	"todo":             "not written yet",
}

// FlowLine lists the reasons for the rows without flow truth, most common first.
func (l LangView) FlowLine() string {
	var ks []string
	for k, n := range l.Flow.Reasons {
		if n > 0 {
			ks = append(ks, k)
		}
	}
	sort.Slice(ks, func(i, j int) bool {
		if a, b := l.Flow.Reasons[ks[i]], l.Flow.Reasons[ks[j]]; a != b {
			return a > b
		}
		return ks[i] < ks[j]
	})
	for i, k := range ks {
		w := flowWords[k]
		if w == "" {
			w = k
		}
		ks[i] = fmt.Sprintf("%d %s", l.Flow.Reasons[k], w)
	}
	return strings.Join(ks, ", ")
}

func newLangView(c Category) LangView {
	l := LangView{ID: c.ID, Title: c.Title, Rows: c.Rows, Flow: c.Flow,
		Done: c.Grammar.Template + c.Grammar.Nondeterministic, Of: c.Grammar.countable(), NA: c.Grammar.Total - c.Grammar.countable(),
		TrapDone: c.Trap.Template + c.Trap.Nondeterministic, TrapOf: c.Trap.countable()}
	for _, r := range c.Rows {
		if n := len(l.Cats); n == 0 || l.Cats[n-1].Name != r.Category {
			l.Cats = append(l.Cats, CatView{Name: r.Category})
		}
		cv := &l.Cats[len(l.Cats)-1]
		cv.Rows = append(cv.Rows, r)
		switch r.State {
		case "template":
			cv.Template++
		case "nondeterministic":
			cv.Nondet++
		case "todo":
			cv.Todo++
		default:
			cv.NA++
		}
	}
	return l
}

// Page is the data of index.html.
type Page struct {
	Langs    []LangView
	Contexts []string   // the context filter's options: combos.BaseContexts, in the order of the plan
	Progs    []ProgView // the languages that have a programs/ tree (the G15 section is printed only then)
	Std      []StdView  // the languages that have a stdlib/ tree (the G16 section is printed only then)
	AnyRet   bool       // some language has a return matrix (the G14 heading is printed only then)
}

func stateWord(r RowInfo) string {
	switch r.State {
	case "template":
		return "fixture and truth"
	case "nondeterministic":
		return "truth for what the language decides"
	case "todo":
		return "not written yet"
	case "not_built":
		return "no template in this language yet"
	}
	return "n/a"
}

var pageFuncs = template.FuncMap{
	"comboLine": func(c ComboCounts) string { return c.line() },
	"comboRows": func(cl *ComboLang) [][]ComboRow {
		var out [][]ComboRow
		for i := 0; i < len(cl.Rows); i += len(cl.Contexts) {
			out = append(out, cl.Rows[i:i+len(cl.Contexts)])
		}
		return out
	},
	"join":          strings.Join,
	"progUnreached": func(r ProgRow) string { return orDash(r.unreachedLine()) },
	"comboName":     func(r ComboRow) string { return r.name() },
	"stateWord":     stateWord,
	"stringWord":    stringWord,
	"stateClass": func(r RowInfo) string {
		if r.State == "n/a" {
			return "na-" + r.NAKind
		}
		return r.State
	},
	"cellLabel": func(r RowInfo) string {
		name := r.Kind
		if r.Variant != "-" {
			name += " " + r.Variant
		}
		w := stateWord(r)
		if r.State == "n/a" {
			w += " (" + r.NAKind + ")"
		}
		return name + ": " + w
	},
	"fixtureURL": func(lang, id string) string { return repoURL + "/tree/main/fixtures/" + lang + "/" + id },
	"truthURL":   func(lang, file string) string { return repoURL + "/blob/main/truth/" + lang + "/" + file },
}

// HTML renders the coverage site page from the per-row data.
func HTML(sum Summary) ([]byte, error) {
	t, err := template.New("index").Funcs(pageFuncs).Parse(pageTmpl)
	if err != nil {
		return nil, err
	}
	var p Page
	for _, c := range combos.BaseContexts("go") {
		p.Contexts = append(p.Contexts, c.Name)
	}
	for _, c := range sum.Categories {
		lv := newLangView(c)
		if cl := sum.Combos[c.ID]; cl != nil && len(cl.Rows) > 0 {
			lv.Combos = cl
		}
		if cl := sum.CombosRet[c.ID]; cl != nil && (len(cl.Rows) > 0 || len(cl.NotBuilt) > 0) {
			lv.CombosRet = cl
			p.AnyRet = true
		}
		p.Langs = append(p.Langs, lv)
	}
	for _, l := range Langs {
		if pl := sum.Programs[l.Lang]; pl != nil {
			p.Progs = append(p.Progs, ProgView{l.Lang, l.Title, pl.Rows})
		}
	}
	for _, l := range Langs {
		if sl := sum.Stdlib[l.Lang]; sl != nil {
			p.Std = append(p.Std, StdView{l.Lang, l.Title, sl})
		}
	}
	var b bytes.Buffer
	if err := t.Execute(&b, p); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// WriteSite writes the GitHub Pages site to dir: index.html, site.css, COVERAGE.md, coverage.json and badges/<name>.json.
func WriteSite(root, dir string) error {
	if err := WriteDir(root, dir); err != nil {
		return err
	}
	sum, err := BuildSummary(root)
	if err != nil {
		return err
	}
	page, err := HTML(sum)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "index.html"), page, 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "site.css"), siteCSS, 0o644); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(dir, "badges"), 0o755); err != nil {
		return err
	}
	for name, bd := range Badges(sum) {
		data, err := json.Marshal(bd)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, "badges", name+".json"), append(data, '\n'), 0o644); err != nil {
			return err
		}
	}
	return nil
}
