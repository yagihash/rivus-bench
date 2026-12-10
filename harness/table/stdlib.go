package table

import (
	"fmt"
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

var stdRowRe = regexp.MustCompile(`^([A-Za-z_][\w.:/*-]*)(@[a-z][a-z0-9_-]*)?$`)

// StdlibID is the id of the truth row of a stdlib entry: <lang>-stdlib-<func>[@<operand>], which names the function and is stable.
func StdlibID(lang, row string) string { return lang + "-stdlib-" + row }

// LoadStdlib reads the stdlib table of a kind and checks the form of its entries: the row names the entry's std function, the kind is the
// file's, the pkg is given, and the entry has one flow whose via is std-call and whose carry is one of Carries.
func LoadStdlib(path, kind string) ([]Meaning, error) {
	if !slices.Contains(StdKinds, kind) {
		return nil, fmt.Errorf("%s: kind %q is not one of %v", path, kind, StdKinds)
	}
	ms, err := LoadMeaning(path)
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
