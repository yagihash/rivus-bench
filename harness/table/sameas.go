package table

import (
	"fmt"
	"sort"
)

// SameAsRequired lists the languages in which every `same-path` row has to name the rows that
// cover it (rule (a) of CheckFlowSameAs). The rules (b) to (d) hold wherever flow_same_as is written.
var SameAsRequired = map[string]bool{"go": true, "dart": true}

// CheckFlowSameAs checks the flow_same_as field of the rows of one language (DESIGN.md §4.1):
//   - (a) when required, a row with flow_reason same-path names at least one row;
//   - (b) every named row is in the table;
//   - (c) every named row has value-flow truth (a meaning entry; a row that is itself same-path has none);
//   - (d) only a same-path row has the field.
//
// It returns every problem, sorted.
func CheckFlowSameAs(rows []Row, ms []Meaning, required bool) []string {
	has := map[string]bool{}
	for _, m := range ms {
		has[m.Row] = true
	}
	inTable := map[string]bool{}
	for _, r := range rows {
		inTable[r.ID()] = true
	}
	var errs []string
	for _, r := range rows {
		id := r.ID()
		switch {
		case r.FlowReason != "same-path" && r.FlowSameAs != nil:
			errs = append(errs, fmt.Sprintf("%s: flow_same_as on a row whose flow_reason is %q, not same-path", id, r.FlowReason))
			continue
		case r.FlowReason == "same-path" && len(r.FlowSameAs) == 0 && required:
			errs = append(errs, id+": flow_reason same-path and no flow_same_as (name the rows that cover it)")
		}
		for _, n := range r.FlowSameAs {
			switch {
			case !inTable[n]:
				errs = append(errs, fmt.Sprintf("%s: flow_same_as names %s, which is not a row of the table", id, n))
			case !has[n]:
				errs = append(errs, fmt.Sprintf("%s: flow_same_as names %s, which has no value-flow truth", id, n))
			}
		}
	}
	sort.Strings(errs)
	return errs
}
