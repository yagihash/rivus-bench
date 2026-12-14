package coverage

import (
	"encoding/json"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/yagihash/rivus-bench/harness/table"
)

// StdRow is one cell of the standard library (G16) matrix: a candidate function of a kind, in one language.
// The candidates of a language are the std functions of its tables templates/<lang>/stdlib/<kind>.json and the
// keys "<kind>--<func>" of templates/<lang>/stdlib/na.json ({"<kind>--<func>": "n/a: <language reason>"}) and of
// todo.json ({"<kind>--<func>": "<why the harness cannot take it yet>"}; ignored once the function has truth).
type StdRow struct {
	ID      string `json:"id"`      // <lang>-std-<kind>--<func>
	Kind    string `json:"kind"`    // strings | format | encoding | errors
	Fixture string `json:"fixture"` // the kind's fixture
	Func    string `json:"func"`
	State   string `json:"state"` // template | n/a | todo
	Reason  string `json:"reason"`
	Carry   string `json:"carry,omitempty"` // the carry of the function's operands, from the truth ("/" between different ones)
	Rows    int    `json:"rows"`            // the flow rows of its operands
}

// StdKind is the summary line of one kind: the flow rows by carry.
type StdKind struct {
	Kind  string         `json:"kind"`
	Cells int            `json:"cells"`
	Carry map[string]int `json:"carry"` // rows by whole | part | derived | none
}

// StdLang is the "stdlib" entry of one language in coverage.json; a language with no stdlib/<lang> tree has none.
type StdLang struct {
	Kinds []StdKind `json:"kinds"`
	Rows  []StdRow  `json:"rows"`
}

// buildStdlib reads the stdlib matrix of lang. A cell is a std function; a key `<kind>--<func>@<operand>` of na.json is a cell of its own (a shape of
// an operation that the language does not allow, docs/SPEC.md §10). nil when stdlib/<lang> is absent.
func buildStdlib(root, lang string) (*StdLang, error) {
	if !exists(filepath.Join(root, "stdlib", lang)) {
		return nil, nil
	}
	tdir := filepath.Join(root, "templates", lang, "stdlib")
	na, err := readFlat(filepath.Join(tdir, "na.json"))
	if err != nil {
		return nil, err
	}
	todo, err := readFlat(filepath.Join(tdir, "todo.json"))
	if err != nil {
		return nil, err
	}
	for _, f := range []struct {
		file string
		tab  map[string]string
	}{{"na.json", na}, {"todo.json", todo}} {
		file := f.file
		for _, k := range slices.Sorted(maps.Keys(f.tab)) {
			if !slices.ContainsFunc(table.StdKinds, func(kind string) bool { return strings.HasPrefix(k, kind+"--") }) {
				return nil, fmt.Errorf("templates/%s/stdlib/%s: key %q does not start with a stdlib kind and `--`, so no cell would show it", lang, file, k)
			}
		}
	}
	out := &StdLang{Kinds: []StdKind{}, Rows: []StdRow{}}
	for _, kind := range table.StdKinds {
		cells := map[string]*StdRow{}
		if exists(filepath.Join(tdir, kind+".json")) {
			ms, err := table.LoadStdlib(filepath.Join(tdir, kind+".json"), kind)
			if err != nil {
				return nil, err
			}
			for _, m := range ms {
				cells[m.Std] = &StdRow{Func: m.Std}
			}
		}
		for _, tab := range []map[string]string{na, todo} {
			for k := range tab {
				if f, ok := strings.CutPrefix(k, kind+"--"); ok {
					cells[f] = &StdRow{Func: f}
				}
			}
		}
		carries, rows := map[string]map[string]bool{}, map[string]int{}
		counts := map[string]int{}
		err := jsonLines(filepath.Join(root, "stdlib", lang, "truth", kind+".flow.jsonl"), func(l []byte) error {
			var r struct {
				Func  string `json:"std_func"`
				Carry string `json:"carry"`
			}
			if err := json.Unmarshal(l, &r); err != nil {
				return err
			}
			if carries[r.Func] == nil {
				carries[r.Func] = map[string]bool{}
			}
			carries[r.Func][r.Carry] = true
			rows[r.Func]++
			counts[r.Carry]++
			return nil
		})
		if err != nil {
			return nil, err
		}
		funcs := make([]string, 0, len(cells))
		for f := range cells {
			funcs = append(funcs, f)
		}
		sort.Strings(funcs)
		for _, f := range funcs {
			r := cells[f]
			r.ID, r.Kind, r.Fixture = lang+"-std-"+kind+"--"+f, kind, kind
			if reason, ok := na[kind+"--"+f]; ok {
				r.State, r.Reason = "n/a", strings.TrimPrefix(reason, "n/a: ")
			} else if reason, ok := todo[kind+"--"+f]; ok && rows[f] == 0 {
				r.State, r.Reason = "todo", reason
			} else if rows[f] > 0 {
				var cs []string
				for c := range carries[f] {
					cs = append(cs, c)
				}
				sort.Strings(cs)
				r.State, r.Carry, r.Rows = "template", strings.Join(cs, "/"), rows[f]
			} else {
				r.State, r.Reason = "todo", "no truth taken"
			}
			out.Rows = append(out.Rows, *r)
		}
		out.Kinds = append(out.Kinds, StdKind{Kind: kind, Cells: len(funcs), Carry: counts})
	}
	return out, nil
}

func (k StdKind) line() string {
	var ps []string
	for _, c := range table.Carries {
		ps = append(ps, fmt.Sprintf("%s %d", c, k.Carry[c]))
	}
	return fmt.Sprintf("%s: %d functions; rows by carry: %s.", k.Kind, k.Cells, strings.Join(ps, ", "))
}

// stdlibSection renders "Standard library (G16)"; it is empty when no language has a stdlib/ tree.
func stdlibSection(sum Summary) string {
	var b strings.Builder
	for _, l := range Langs {
		sl := sum.Stdlib[l.Lang]
		if sl == nil {
			continue
		}
		if b.Len() == 0 {
			b.WriteString("\n## Standard library (G16)\n\nEach candidate std function of a kind. A cell is `template` (the truth is committed, with its carry), `n/a: <language reason>` or `todo: <reason>`.\n")
		}
		fmt.Fprintf(&b, "\n### %s\n\n", l.Title)
		for _, k := range sl.Kinds {
			b.WriteString("- " + k.line() + "\n")
		}
		b.WriteString("\n| Function | Kind | State | Carry | Rows |\n|---|---|---|---|---|\n")
		for _, r := range sl.Rows {
			st := r.State
			if r.Reason != "" {
				st += ": " + r.Reason
			}
			fmt.Fprintf(&b, "| `%s` | %s | %s | %s | %d |\n", cell(r.ID), r.Kind, cell(st), orDash(r.Carry), r.Rows)
		}
	}
	return b.String()
}
