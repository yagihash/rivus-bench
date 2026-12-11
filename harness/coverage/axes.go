package coverage

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/yagihash/rivus-bench/harness/axes"
)

// AxisRow is one cell of the Axes (G24) matrix: a variant of an axis in one language.
type AxisRow struct {
	ID      string `json:"id"` // <lang>-axis-<axis>--<variant>
	Axis    string `json:"axis"`
	Variant string `json:"variant"`
	State   string `json:"state"` // template | n/a | todo
	Reason  string `json:"reason"`
	Rows    int    `json:"rows"` // the flow rows of the fixture, flows and controls
}

// AxisLang is the "axes" entry of one language in coverage.json; a language with no axes/<lang> tree has none.
type AxisLang struct {
	Rows []AxisRow `json:"rows"`
}

// buildAxes reads the cells of lang, one for each variant of axes.Plan: `template` when the table has a body for it and its truth is
// taken, `n/a` with the table's reason, `todo` when the table, the variant or the truth is not there yet. nil when axes/<lang> is absent.
func buildAxes(root, lang string) (*AxisLang, error) {
	if !exists(axes.Dir(root, lang)) {
		return nil, nil
	}
	tables, err := axes.Load(axes.TablesDir(root, lang))
	if err != nil {
		return nil, err
	}
	out := &AxisLang{Rows: []AxisRow{}}
	for _, p := range axes.Plan {
		for _, name := range p.Variants {
			r := AxisRow{ID: lang + "-axis-" + axes.ID(p.Axis, name), Axis: p.Axis, Variant: name}
			var v *axes.Variant
			for i, tv := range tables[p.Axis].Variants {
				if tv.Name == name {
					v = &tables[p.Axis].Variants[i]
				}
			}
			flow := filepath.Join(axes.TruthDir(root, lang), axes.ID(p.Axis, name)+".flow.jsonl")
			switch {
			case v == nil:
				r.State, r.Reason = "todo", "no template for the variant yet"
			case v.NA != "":
				r.State, r.Reason = "n/a", strings.TrimPrefix(v.NA, "n/a: ")
			case !exists(flow):
				r.State, r.Reason = "todo", "no truth taken"
			default:
				r.State = "template"
				if r.Rows, err = countLines(flow); err != nil {
					return nil, err
				}
			}
			out.Rows = append(out.Rows, r)
		}
	}
	return out, nil
}

// axesSection renders "Axes (G24)"; it is empty when no language has an axes/ tree.
func axesSection(sum Summary) string {
	var b strings.Builder
	for _, l := range Langs {
		al := sum.Axes[l.Lang]
		if al == nil {
			continue
		}
		if b.Len() == 0 {
			b.WriteString("\n## Axes (G24)\n\nEach variant of each axis in each language: a pair of a flow and its control for an int and a string. A cell is `template` (fixture and truth are committed), `n/a: <reason>` or `todo: <reason>`.\n")
		}
		fmt.Fprintf(&b, "\n### %s\n\n| Cell | State | Rows |\n|---|---|---|\n", l.Title)
		for _, r := range al.Rows {
			st := r.State
			if r.Reason != "" {
				st += ": " + r.Reason
			}
			fmt.Fprintf(&b, "| `%s` | %s | %d |\n", r.ID, cell(st), r.Rows)
		}
	}
	return b.String()
}

// CheckAxesNoTodo is the axes part of check-grammar --no-todo: a todo cell, or an n/a without a real reason (the same rule as the
// programs cells).
func CheckAxesNoTodo(root, lang string) []string {
	sum, err := BuildSummary(root)
	if err != nil {
		return []string{err.Error()}
	}
	var errs []string
	if al := sum.Axes[lang]; al != nil {
		for _, r := range al.Rows {
			switch reason := strings.TrimSpace(r.Reason); {
			case r.State == "todo":
				errs = append(errs, fmt.Sprintf("axes cell %s: state todo (%s)", r.ID, r.Reason))
			case r.State == "n/a" && (reason == "" || strings.EqualFold(reason, "hard")):
				errs = append(errs, fmt.Sprintf("axes cell %s: n/a without a real reason (%q)", r.ID, r.Reason))
			}
		}
	}
	return errs
}
