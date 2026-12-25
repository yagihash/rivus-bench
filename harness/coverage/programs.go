package coverage

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/yagihash/rivus-bench/harness/programs"
)

// ProgRow is one cell of the Programs (G15) matrix: a program in one language.
type ProgRow struct {
	ID        string         `json:"id"` // <lang>-prog-<name>
	Program   string         `json:"program"`
	State     string         `json:"state"` // template | n/a | todo | not_built
	Reason    string         `json:"reason"`
	Sources   []string       `json:"sources"`
	Sinks     []string       `json:"sinks"`
	Reached   int            `json:"reached"`
	Unreached map[string]int `json:"unreached"` // by reason class
	CallsRows int            `json:"calls_rows"`
	Ctxs      []string       `json:"ctxs"`
	Kinds     []string       `json:"kinds"`
}

// ProgLang is the "programs" entry of one language in coverage.json; a language with no programs/<lang> tree has none.
type ProgLang struct {
	Rows []ProgRow `json:"rows"`
}

// buildPrograms reads the programs of lang: the names are those of templates/*/programs/<name> in any language, the
// n/a of a language are in templates/<lang>/programs/na.json ({"<name>": "reason"}). nil when programs/<lang> is absent.
func buildPrograms(root, lang string) (*ProgLang, error) {
	if !exists(filepath.Join(root, "programs", lang)) {
		return nil, nil
	}
	seen := map[string]bool{}
	for _, l := range Langs {
		es, _ := os.ReadDir(filepath.Join(root, "templates", l.Lang, "programs"))
		for _, e := range es {
			if e.IsDir() && !strings.HasPrefix(e.Name(), "_") {
				seen[e.Name()] = true
			}
		}
	}
	na, err := readFlat(filepath.Join(root, "templates", lang, "programs", "na.json"))
	if err != nil {
		return nil, err
	}
	var names []string
	for n := range seen {
		names = append(names, n)
	}
	sort.Strings(names)
	out := &ProgLang{Rows: []ProgRow{}}
	for _, n := range names {
		r := ProgRow{ID: lang + "-prog-" + n, Program: n, Unreached: map[string]int{}}
		reach := filepath.Join(root, "templates", lang, "programs", n, "reach.json")
		var rc *programs.Reach
		if exists(reach) {
			if rc, err = readReach(reach); err != nil {
				return nil, err
			}
		}
		if rc != nil {
			r.Sources, r.Sinks = uniq(rc.Reach, func(e programs.Entry) string { return e.From }), uniq(rc.Reach, func(e programs.Entry) string { return e.To })
			r.Ctxs, r.Kinds = []string{}, sorted(rc.Uses.Kinds)
		}
		base := filepath.Join(root, "programs", lang)
		flow := filepath.Join(base, "truth", n+".flow.jsonl")
		reason, isNA := na[n]
		switch {
		case isNA:
			r.State, r.Reason = "n/a", strings.TrimPrefix(reason, "n/a: ")
		case !exists(filepath.Join(root, "templates", lang, "programs", n)):
			// a program only another language has: not built here, so no todo (as the return matrix, G14)
			r.State, r.Reason = "not_built", "no template in "+lang
		case rc == nil:
			r.State, r.Reason = "todo", "no reach.json"
		case !exists(filepath.Join(base, n, "program.json")):
			r.State, r.Reason = "todo", "program not generated"
		case !exists(flow):
			r.State, r.Reason = "todo", "no truth taken"
		default:
			r.State = "template"
			if r.Reached, r.Unreached, r.Ctxs, err = countReach(flow); err != nil {
				return nil, err
			}
			if r.CallsRows, err = countLines(filepath.Join(base, "truth", n+".calls.jsonl")); err != nil {
				return nil, err
			}
		}
		out.Rows = append(out.Rows, r)
	}
	return out, nil
}

// readReach reads what a coverage row takes from reach.json. Unknown fields pass, unlike in programs.LoadReach, with which the take
// reads the file: truth-diff builds the table of a released tree with this code, and its reach.json may have fields that are gone.
func readReach(path string) (*programs.Reach, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var rc programs.Reach
	if err := json.Unmarshal(b, &rc); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &rc, nil
}

func uniq(es []programs.Entry, f func(programs.Entry) string) []string {
	m := map[string]bool{}
	for _, e := range es {
		m[f(e)] = true
	}
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return sorted(out)
}

func sorted(s []string) []string {
	out := append([]string{}, s...)
	sort.Strings(out)
	return out
}

func jsonLines(path string, f func(line []byte) error) error {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil
	} else if err != nil {
		return err
	}
	for _, l := range bytes.Split(data, []byte("\n")) {
		if len(bytes.TrimSpace(l)) > 0 {
			if err := f(l); err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
		}
	}
	return nil
}

func countLines(path string) (n int, err error) {
	err = jsonLines(path, func([]byte) error { n++; return nil })
	return
}

// countReach counts the rows of a program's flow truth (reached, and unreached by their reason class) and returns the union of their
// ctxs.
func countReach(path string) (int, map[string]int, []string, error) {
	reached, un, ctxs := 0, map[string]int{}, map[string]bool{}
	err := jsonLines(path, func(l []byte) error {
		var r struct {
			Flow   bool     `json:"flow"`
			Reason string   `json:"reason"`
			Ctxs   []string `json:"ctxs"`
		}
		if err := json.Unmarshal(l, &r); err != nil {
			return err
		}
		if r.Flow {
			reached++
		} else {
			un[r.Reason]++
		}
		for _, c := range r.Ctxs {
			ctxs[c] = true
		}
		return nil
	})
	var cs []string
	for c := range ctxs {
		cs = append(cs, c)
	}
	return reached, un, sorted(cs), err
}

func (r ProgRow) unreachedLine() string {
	var ks []string
	for k := range r.Unreached {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	for i, k := range ks {
		ks[i] = fmt.Sprintf("%s %d", k, r.Unreached[k])
	}
	return strings.Join(ks, ", ")
}

func ticks(s []string) string {
	if len(s) == 0 {
		return "-"
	}
	return "`" + strings.Join(s, "`, `") + "`"
}

// programsSection renders "Programs (G15)"; it is empty when no language has a programs/ tree.
func programsSection(sum Summary) string {
	var b strings.Builder
	for _, l := range Langs {
		pl := sum.Programs[l.Lang]
		if pl == nil {
			continue
		}
		if b.Len() == 0 {
			b.WriteString("\n## Programs (G15)\n\nEach program of templates/<lang>/programs in each language. A cell is `template` (program and truth are committed), `n/a: <reason>`, `not_built: <reason>` (no template in that language) or `todo: <reason>`.\n")
		}
		fmt.Fprintf(&b, "\n### %s\n\n| Program | State | Sources | Sinks | Reached | Unreached | Calls rows | Contexts | Kinds |\n|---|---|---|---|---|---|---|---|---|\n", l.Title)
		for _, r := range pl.Rows {
			st := r.State
			if r.Reason != "" {
				st += ": " + r.Reason
			}
			fmt.Fprintf(&b, "| `%s` | %s | %s | %s | %d | %s | %d | %s | %s |\n", r.ID, cell(st), cell(ticks(r.Sources)), cell(ticks(r.Sinks)), r.Reached, cell(orDash(r.unreachedLine())), r.CallsRows, cell(ticks(r.Ctxs)), cell(ticks(r.Kinds)))
		}
	}
	return b.String()
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// CheckProgramsNoTodo is the programs part of check-grammar --no-todo: a todo cell, or an n/a without a real reason.
func CheckProgramsNoTodo(root, lang string) []string {
	sum, err := BuildSummary(root)
	if err != nil {
		return []string{err.Error()}
	}
	var errs []string
	if pl := sum.Programs[lang]; pl != nil {
		for _, r := range pl.Rows {
			if m := noTodoProblem("programs", r.ID, r.State, r.Reason, true); m != "" {
				errs = append(errs, m)
			}
		}
	}
	return errs
}
