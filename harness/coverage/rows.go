package coverage

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/yagihash/rivus-bench/harness/gen"
	"github.com/yagihash/rivus-bench/harness/table"
	"github.com/yagihash/rivus-bench/harness/truth"
)

// TrapCategory is the category of the trap rows.
const TrapCategory = "traps"

// RowInfo is one row of the table as coverage.json (and the site) show it.
type RowInfo struct {
	Kind     string `json:"kind"`
	Variant  string `json:"variant"` // "-" when the kind is not split
	Category string `json:"category"`
	Source   string `json:"source"` // grammar | trap
	State    string `json:"state"`  // template | nondeterministic | todo | n/a
	// Arch is the machine the row's truth is taken on, for a row that is for one machine only.
	Arch string `json:"arch,omitempty"`
	// NAKind tells the n/a rows apart: judged (by a person), structural or lexical.
	NAKind string `json:"na_kind,omitempty"`
	Reason string `json:"reason,omitempty"`
	// Fixture is the fixture id (a directory of fixtures/<lang>); a trap row that points at the
	// fixtures of other rows lists them in Fixtures instead.
	Fixture  string   `json:"fixture,omitempty"`
	Fixtures []string `json:"fixtures,omitempty"`
	// Truth is the names of the truth files of the row under truth/<lang>.
	Truth []string `json:"truth,omitempty"`
	// Flow is "yes" for a row with value-flow truth, else the reason for none.
	Flow string `json:"flow"`
	// String is the string state of a row with flow truth: "yes", a string_reason or "todo".
	String string `json:"string,omitempty"`
	// ID is the anchor of the row on the site.
	ID string `json:"id"`
}

func naKind(lang string, r table.Row) string {
	switch {
	case r.State != "n/a":
		return ""
	case isLexical(lang, r):
		return "lexical"
	case r.Structural:
		return "structural"
	}
	return "judged"
}

// buildRows returns the rows of a language ordered by category, then kind, then variant (traps last).
func buildRows(root, lang string, rows []table.Row, has map[string]bool, flows map[string]flowInfo) ([]RowInfo, error) {
	files := map[string][]string{} // truth files by fixture id
	ents, err := os.ReadDir(filepath.Join(root, "truth", lang))
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	for _, e := range ents {
		if id, _, ok := strings.Cut(e.Name(), "."); ok && !strings.HasPrefix(e.Name(), "_") && !strings.HasSuffix(e.Name(), truth.InputsExt) { // an input hash file is not truth
			files[id] = append(files[id], e.Name())
		}
	}
	rank := map[string]int{TrapCategory: 1 << 20}
	for i, c := range categoryOrder[lang] {
		rank[c] = i
	}
	out := make([]RowInfo, 0, len(rows))
	for _, r := range rows {
		cat := TrapCategory
		if r.Source != "trap" {
			cat = KindCategory(lang, r.Kind)
		}
		fid := gen.ID(r)
		ri := RowInfo{Kind: r.Kind, Variant: r.Variant, Category: cat, Source: r.Source, State: r.State, Arch: r.Arch,
			NAKind: naKind(lang, r), Reason: r.Reason, Flow: "yes", ID: lang + "-" + fid}
		if reason := RowFlowReason(r, has); reason != "" {
			ri.Flow = reason
		} else {
			ri.String = StringState(r, flows[r.ID()])
		}
		switch {
		case r.Pointer():
			ri.Fixtures = append([]string(nil), r.Fixtures...)
		case r.Generated():
			ri.Fixture = fid
			ri.Truth = files[fid]
		}
		out = append(out, ri)
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if rank[a.Category] != rank[b.Category] {
			return rank[a.Category] < rank[b.Category]
		}
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		return a.Variant < b.Variant
	})
	return out, nil
}

// noTodoProblem is the --no-todo problem of one cell of a matrix (kind names the matrix: combos, programs, axes), or "" when the cell is fine:
// a todo cell, or an n/a without a real reason. withReason adds a todo cell's reason to its message.
func noTodoProblem(kind, id, state, reason string, withReason bool) string {
	switch trimmed := strings.TrimSpace(reason); {
	case state == "todo" && withReason:
		return fmt.Sprintf("%s cell %s: state todo (%s)", kind, id, reason)
	case state == "todo":
		return fmt.Sprintf("%s cell %s: state todo", kind, id)
	case state == "n/a" && (trimmed == "" || strings.EqualFold(trimmed, "hard")):
		return fmt.Sprintf("%s cell %s: n/a without a real reason (%q)", kind, id, reason)
	}
	return ""
}
