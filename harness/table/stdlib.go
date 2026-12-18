package table

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// The stdlib tables (templates/<lang>/stdlib/<kind>.json) are meaning tables of the form of meaning.go with one entry per operand of one
// std function: `row` is `<std>` or `<std>@<operand>`, `std` the function, `pkg` its package (a Go import path, a Dart library such as
// `dart:convert`, a Rust path), `kind` the table's kind, and the entry's one flow has `via` std-call and a `carry` claim. The truth
// row's id is StdlibID(lang, row). The claim is checked against the runs (a later stage); LoadStdlib checks the form only.

// StdKinds is the closed list of kinds of the stdlib tables.
var StdKinds = []string{"strings", "format", "encoding", "errors", "collections"}

// Carries are the values of a claim: whole (the sink is the source), part (a piece of it), derived (an int decided by it), none.
var Carries = []string{"whole", "part", "derived", "none"}

var stdRowRe = regexp.MustCompile(`^([A-Za-z_][\w.:/*]*(?:-[\w.:/*]+)*)(@[a-z][a-z0-9_]*(?:-[a-z0-9_]+)*)?$`)

// StdlibID is the id of the truth row of a stdlib entry: <lang>-stdlib-<func>[@<operand>], which names the function and is stable.
func StdlibID(lang, row string) string { return lang + "-stdlib-" + row }

// LoadStdlib reads the stdlib table of a kind and checks the form of its entries: the row names the entry's std function, the kind is the
// file's, the pkg is given, and the entry has one flow whose via is std-call and whose carry is one of Carries.
func LoadStdlib(path, kind string) ([]Meaning, error) {
	if !slices.Contains(StdKinds, kind) {
		return nil, fmt.Errorf("%s: kind %q is not one of %v", path, kind, StdKinds)
	}
	plain, _, _, err := splitExtras(path)
	if err != nil {
		return nil, err
	}
	if plain != path {
		defer os.RemoveAll(filepath.Dir(plain))
	}
	ms, err := LoadMeaning(plain)
	if err != nil {
		return nil, err
	}
	for _, m := range ms {
		bad := func(msg string) error { return fmt.Errorf("%s: %s: %s", path, m.Row, msg) }
		match := stdRowRe.FindStringSubmatch(m.Row)
		switch {
		case match == nil || match[1] != m.Std:
			return nil, bad("the row is std or std@operand, and std is the entry's std")
		case m.Kind != kind || m.Pkg == "":
			return nil, bad(fmt.Sprintf("kind is %q (the file's), and pkg is required", kind))
		case len(m.Flows) != 1 || m.Flows[0].Via != "std-call" || !slices.Contains(Carries, m.Flows[0].Carry):
			return nil, bad(fmt.Sprintf("one flow with via std-call and carry %v is required", Carries))
		}
	}
	return ms, nil
}

// StdImplicitCalls are the `implicit_calls` of the entries of a stdlib table, by row: the implicit-call kinds that the entry's call makes
// (`std-callback` for a closure that std calls, `range-func` for a loop over an iterator). An implicit call that a run observes and no listed
// kind claims fails the take; a listed kind that is not observed is allowed. The field is read here and not by Meaning, whose file the Rust
// input hash covers (a new field there would move the hash of every Rust fixture).
func StdImplicitCalls(path string, ms []Meaning) (map[string][]string, error) {
	plain, kinds, _, err := splitExtras(path)
	if err != nil {
		return nil, err
	}
	if plain != path {
		os.RemoveAll(filepath.Dir(plain))
	}
	for row := range kinds {
		if !hasRow(ms, row) {
			return nil, fmt.Errorf("%s: implicit_calls is set on %q, which is no entry of the table", path, row)
		}
	}
	return kinds, nil
}

// StdHTMLPass is the entries of a stdlib table that have `html_pass: true`, by row: the take runs them once more with a source string that holds
// the characters HTML escapes, and says in the row whether the sink still holds it as it was (docs/SPEC.md §10, the HTML pass). Only an entry with
// the carry whole and a string sink may have it. Like `implicit_calls`, the field is read here and not by Meaning, whose file the Rust input hash covers.
func StdHTMLPass(path string, ms []Meaning) (map[string]bool, error) {
	plain, _, html, err := splitExtras(path)
	if err != nil {
		return nil, err
	}
	if plain != path {
		os.RemoveAll(filepath.Dir(plain))
	}
	for row := range html {
		if !hasRow(ms, row) {
			return nil, fmt.Errorf("%s: html_pass is set on %q, which is no entry of the table", path, row)
		}
	}
	for _, m := range ms {
		if f := m.Flows[0]; html[m.Row] && (f.Carry != "whole" || SinkType(f) != TypeString) {
			return nil, fmt.Errorf("%s: %s: html_pass is for an entry with the carry whole and a string sink", path, m.Row)
		}
	}
	return html, nil
}

// hasRow says whether an entry of ms has this row name.
func hasRow(ms []Meaning, row string) bool {
	return slices.ContainsFunc(ms, func(m Meaning) bool { return m.Row == row })
}

// splitExtras reads a stdlib table and, when an entry has `implicit_calls` or `html_pass`, writes the table without those fields to a temporary
// directory (the caller removes it) and returns its path, with the fields by row. A table without them is returned as it is.
func splitExtras(path string) (string, map[string][]string, map[string]bool, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return path, nil, nil, nil
	} else if err != nil {
		return "", nil, nil, err
	}
	var raw []map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return "", nil, nil, fmt.Errorf("%s: %w", path, err)
	}
	kinds, html, found := map[string][]string{}, map[string]bool{}, false
	for _, e := range raw {
		var row string
		if v, ok := e["implicit_calls"]; ok {
			var ks []string
			if json.Unmarshal(e["row"], &row) != nil || json.Unmarshal(v, &ks) != nil {
				return "", nil, nil, fmt.Errorf("%s: implicit_calls is a list of kinds, and row a string", path)
			}
			kinds[row], found = ks, true
			delete(e, "implicit_calls")
		}
		if v, ok := e["html_pass"]; ok {
			var on bool
			if json.Unmarshal(e["row"], &row) != nil || json.Unmarshal(v, &on) != nil {
				return "", nil, nil, fmt.Errorf("%s: html_pass is a bool, and row a string", path)
			}
			html[row], found = on, true
			delete(e, "html_pass")
		}
	}
	if !found {
		return path, nil, nil, nil
	}
	out, err := json.Marshal(raw)
	if err != nil {
		return "", nil, nil, err
	}
	dir, err := os.MkdirTemp("", "stdlib-table-")
	if err != nil {
		return "", nil, nil, err
	}
	plain := filepath.Join(dir, filepath.Base(path))
	if err := os.WriteFile(plain, out, 0o644); err != nil {
		os.RemoveAll(dir)
		return "", nil, nil, err
	}
	return plain, kinds, html, nil
}

// CheckStdlib returns the problems of the entries of one kind taken together: it has at least one claim of each carry. A derived claim
// is paired with a none control of its kind by this rule (the none claim is the control: a function whose result is the same for every source).
func CheckStdlib(kind string, ms []Meaning) (errs []string) {
	ids := map[string]bool{}
	for _, m := range ms {
		if id := m.Flows[0].ID; ids[id] {
			errs = append(errs, fmt.Sprintf("stdlib %s: flow id %q is used twice (the variant functions of a kind share one file)", kind, id))
		}
		ids[m.Flows[0].ID] = true
	}
	var missing []string
	for _, c := range Carries {
		if !slices.ContainsFunc(ms, func(m Meaning) bool { return m.Flows[0].Carry == c }) {
			missing = append(missing, c)
		}
	}
	if len(missing) > 0 {
		errs = append(errs, fmt.Sprintf("stdlib %s: no entry claims %s", kind, strings.Join(missing, ", ")))
	}
	return errs
}
