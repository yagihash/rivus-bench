package coverage

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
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
}

// Page is the data of index.html.
type Page struct {
	Langs []LangView
}

var pageFuncs = template.FuncMap{
	"stateWord": func(r RowInfo) string {
		switch r.State {
		case "template":
			return "fixture and truth"
		case "nondeterministic":
			return "truth for what the language decides"
		case "todo":
			return "not written yet"
		}
		return "n/a"
	},
	"stateClass": func(r RowInfo) string {
		if r.State == "n/a" {
			return "na-" + r.NAKind
		}
		return r.State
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
	for _, c := range sum.Categories {
		p.Langs = append(p.Langs, LangView{c.ID, c.Title, c.Rows})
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
