package coverage

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/yagihash/rivus-bench/harness/codegen"
)

// CodegenRow is one cell of the Codegen (G29) matrix: a mechanism of a shape in one language.
type CodegenRow struct {
	ID        string `json:"id"` // <lang>-codegen-<shape>--<mechanism>
	Shape     string `json:"shape"`
	Mechanism string `json:"mechanism"`
	State     string `json:"state"` // template | n/a | todo
	Reason    string `json:"reason"`
	Rows      int    `json:"rows"` // the flow rows of the fixture, flows and controls
}

// CodegenLang is the "codegen" entry of one language in coverage.json; a language with no codegen/<lang> tree has none.
type CodegenLang struct {
	Rows []CodegenRow `json:"rows"`
}

// buildCodegen reads the cells of lang, one for each mechanism of codegen.PlanFor: `template` when the table has a body for it and its
// truth is taken, `n/a` with the table's reason, `todo` when the table, the variant or the truth is not there yet. nil when codegen/<lang>
// is absent.
func buildCodegen(root, lang string) (*CodegenLang, error) {
	if !exists(codegen.Dir(root, lang)) {
		return nil, nil
	}
	tables, err := codegen.Load(codegen.TablesDir(root, lang))
	if err != nil {
		return nil, err
	}
	out := &CodegenLang{Rows: []CodegenRow{}}
	for _, p := range codegen.PlanFor(lang) {
		for _, name := range p.Mechanisms {
			r := CodegenRow{ID: lang + "-codegen-" + codegen.ID(p.Shape, name), Shape: p.Shape, Mechanism: name}
			var v *codegen.Variant
			for i, tv := range tables[p.Shape].Variants {
				if tv.Name == name {
					v = &tables[p.Shape].Variants[i]
				}
			}
			flow := filepath.Join(codegen.TruthDir(root, lang), codegen.ID(p.Shape, name)+".flow.jsonl")
			switch {
			case v == nil:
				r.State, r.Reason = "todo", "no template for the mechanism yet"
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

// codegenSection renders "Codegen (G29)"; it is empty when no language has a codegen/ tree.
func codegenSection(sum Summary) string {
	var b strings.Builder
	for _, l := range Langs {
		cl := sum.Codegen[l.Lang]
		if cl == nil {
			continue
		}
		if b.Len() == 0 {
			b.WriteString("\n## Codegen (G29)\n\nEach mechanism of each shape in each language: a flow and its control for generated code. A cell is `template` (fixture and truth are committed), `n/a: <reason>` or `todo: <reason>`.\n")
		}
		fmt.Fprintf(&b, "\n### %s\n\n| Cell | State | Rows |\n|---|---|---|\n", l.Title)
		for _, r := range cl.Rows {
			st := r.State
			if r.Reason != "" {
				st += ": " + r.Reason
			}
			fmt.Fprintf(&b, "| `%s` | %s | %d |\n", r.ID, cell(st), r.Rows)
		}
	}
	return b.String()
}

// CheckCodegenNoTodo is the codegen part of check-grammar --no-todo: a todo cell, or an n/a without a real reason (the same rule as the
// axes cells).
func CheckCodegenNoTodo(root, lang string) []string {
	sum, err := BuildSummary(root)
	if err != nil {
		return []string{err.Error()}
	}
	var errs []string
	if cl := sum.Codegen[lang]; cl != nil {
		for _, r := range cl.Rows {
			if m := noTodoProblem("codegen", r.ID, r.State, r.Reason, true); m != "" {
				errs = append(errs, m)
			}
		}
	}
	return errs
}
