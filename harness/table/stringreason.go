package table

import (
	"sort"
)

// StringReasons is the closed set of reasons for a row that has value-flow truth but no
// flow of type string and no flow whose sink type is string (docs/SPEC.md §4, "Rows without a string flow"). Each needs a reason text.
var StringReasons = []string{"int-only"}

// HasStringFlow reports whether a meaning entry has a flow of type string, or whose sink type is
// string (a string value reaches the sink).
func HasStringFlow(m Meaning) bool {
	for _, f := range m.Flows {
		if FlowType(f) == TypeString || SinkType(f) == TypeString {
			return true
		}
	}
	return false
}

// CheckStringReasons checks string_reason of the rows of one language against its meaning
// entries. The errors: an unknown value, a row without a meaning entry, a row that already has a
// string flow, and an empty reason text. The warnings: a row with flow truth that has neither a
// string flow nor string_reason (coverage.CheckNoTodo makes it an error under --no-todo). Both are
// returned sorted.
func CheckStringReasons(rows []Row, ms []Meaning) (errs, warns []string) {
	byRow := map[string]Meaning{}
	for _, m := range ms {
		byRow[m.Row] = m
	}
	for _, r := range rows {
		id := r.ID()
		m, has := byRow[id]
		switch {
		case r.StringReason != "":
			switch {
			case !oneOf(r.StringReason, StringReasons...):
				errs = append(errs, id+": string_reason "+quote(r.StringReason)+" is not one of "+join(StringReasons))
			case !has:
				errs = append(errs, id+": string_reason on a row without a meaning entry")
			case HasStringFlow(m):
				errs = append(errs, id+": string_reason on a row that has a string flow")
			case r.Reason == "":
				errs = append(errs, id+": string_reason "+r.StringReason+" without a reason text")
			}
		case has && !HasStringFlow(m):
			warns = append(warns, id+": flow truth with neither a string flow nor string_reason")
		}
	}
	sort.Strings(errs)
	sort.Strings(warns)
	return errs, warns
}

func quote(s string) string { return `"` + s + `"` }

func join(ss []string) string {
	out := ""
	for i, s := range ss {
		if i > 0 {
			out += ", "
		}
		out += s
	}
	return out
}
