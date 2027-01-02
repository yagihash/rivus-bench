package coverage

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/yagihash/rivus-bench/harness/library"
)

// LibraryRow is one cell of the library matrix: a way of turning the setting on, in one placement, in one language.
type LibraryRow struct {
	ID        string `json:"id"` // <lang>-library-<way>--<placement>
	Way       string `json:"way"`
	Placement string `json:"placement"`
	State     string `json:"state"` // template | todo
	Reason    string `json:"reason"`
	Rows      int    `json:"rows"` // the flow rows of the fixture, flows and controls
}

// LibraryLang is the "library" entry of one language in coverage.json; a language with no library/<lang> tree has none.
type LibraryLang struct {
	Rows []LibraryRow `json:"rows"`
}

// buildLibrary reads the cells of lang, one for each cell of library.PlanFor. nil when library/<lang> is absent.
func buildLibrary(root, lang string) (*LibraryLang, error) {
	if !exists(library.Dir(root, lang)) {
		return nil, nil
	}
	return libraryCells(root, lang, library.PlanFor(lang))
}

// libraryCells is the state of each of the cells: `template` when its truth is taken, else `todo`. The plan lists delivered cells only,
// so there is no `n/a`.
func libraryCells(root, lang string, cells []library.Cell) (*LibraryLang, error) {
	out := &LibraryLang{Rows: []LibraryRow{}}
	for _, c := range cells {
		r := LibraryRow{ID: lang + "-library-" + c.ID(), Way: string(c.Way), Placement: string(c.Placement)}
		flow := filepath.Join(library.TruthDir(root, lang), c.ID()+".flow.jsonl")
		if !exists(flow) {
			r.State, r.Reason = "todo", "no truth taken"
		} else {
			r.State = "template"
			var err error
			if r.Rows, err = countLines(flow); err != nil {
				return nil, err
			}
		}
		out.Rows = append(out.Rows, r)
	}
	return out, nil
}

// librarySection renders "Library"; it is empty when no language has a library/ tree.
func librarySection(sum Summary) string {
	var b strings.Builder
	for _, l := range Langs {
		ll := sum.Library[l.Lang]
		if ll == nil {
			continue
		}
		if b.Len() == 0 {
			b.WriteString("\n## Library\n\nEach way of turning on a setting of a library's public API, in each placement of the library and its callers: flows and their controls. A cell is `template` (fixture and truth are committed) or `todo: <reason>`.\n")
		}
		fmt.Fprintf(&b, "\n### %s\n\n| Cell | State | Rows |\n|---|---|---|\n", l.Title)
		for _, r := range ll.Rows {
			st := r.State
			if r.Reason != "" {
				st += ": " + r.Reason
			}
			fmt.Fprintf(&b, "| `%s` | %s | %d |\n", r.ID, cell(st), r.Rows)
		}
	}
	return b.String()
}

// CheckLibraryNoTodo is the library part of check-grammar --no-todo: a todo cell.
func CheckLibraryNoTodo(root, lang string) []string {
	sum, err := BuildSummary(root)
	if err != nil {
		return []string{err.Error()}
	}
	var errs []string
	if ll := sum.Library[lang]; ll != nil {
		for _, r := range ll.Rows {
			if m := noTodoProblem("library", r.ID, r.State, r.Reason, true); m != "" {
				errs = append(errs, m)
			}
		}
	}
	return errs
}
