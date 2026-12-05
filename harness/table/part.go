package table

import (
	"fmt"
	"sort"
	"strings"
)

// The two fixed n/a reasons of a Rust production that is not a run-time form of its own
// (DESIGN.md §1.3). A person does not word them per row.
const (
	// AlternationReason is the reason of a production that only chooses among other productions.
	AlternationReason = "alternation of other productions: each alternative is a row of its own"
	partPrefix        = "part of "
	partMiddle        = ": covered by the row of "
)

// PartReason is the reason of a production used only inside the productions of covers, each a
// row id (`kind` or `kind#variant`): the rows of the covering forms carry what it does.
func PartReason(covers ...string) string {
	list := strings.Join(covers, ", ")
	return partPrefix + list + partMiddle + list
}

// looksStructural reports whether a reason is worded like a structural one.
func looksStructural(reason string) bool {
	return strings.HasPrefix(reason, "alternation") || strings.HasPrefix(reason, partPrefix)
}

// ValidatePartReasons checks the structural rows (DESIGN.md §1.3): a row with structural set is
// an n/a grammar row whose reason is AlternationReason or exactly the part form, and each row
// id a part reason names exists and is not itself n/a (a kind without a variant needs one of
// its rows that is not n/a). An n/a row without structural has no reason of that form.
func ValidatePartReasons(rows []Row) []string {
	byID := map[string]Row{}
	live := map[string]bool{} // kinds with a row that is not n/a
	for _, r := range rows {
		byID[r.ID()] = r
		if r.State != "n/a" {
			live[r.Kind] = true
		}
	}
	var errs []string
	for _, r := range rows {
		bad := func(format string, a ...any) { errs = append(errs, r.ID()+": "+fmt.Sprintf(format, a...)) }
		switch {
		case r.Structural && (r.Source != "grammar" || r.State != "n/a"):
			bad("structural is for n/a grammar rows")
			continue
		case !r.Structural:
			if r.Source == "grammar" && r.State == "n/a" && looksStructural(r.Reason) {
				bad("the reason is worded like a structural one: set structural, or give a reason of your own")
			}
			continue
		case r.Reason == AlternationReason:
			continue
		case !strings.HasPrefix(r.Reason, partPrefix):
			bad("a structural row has the reason %q or %q", AlternationReason, PartReason("<kind>"))
			continue
		}
		list, rest, ok := strings.Cut(strings.TrimPrefix(r.Reason, partPrefix), partMiddle)
		if !ok || rest != list || list == "" {
			bad("a part row has the reason %q", PartReason("<kind>"))
			continue
		}
		for _, id := range strings.Split(list, ", ") {
			kind, variant, hasVariant := strings.Cut(id, "#")
			switch c, found := byID[id]; {
			case id == r.ID() || kind == r.Kind:
				bad("covered by itself (%s)", id)
			case hasVariant && !found:
				bad("covering row %s does not exist", id)
			case hasVariant && c.State == "n/a":
				bad("covering row %s is n/a (variant %s)", id, variant)
			case !hasVariant && !live[kind]:
				bad("covering kind %s does not exist or has only n/a rows", id)
			}
		}
	}
	sort.Strings(errs)
	return errs
}
