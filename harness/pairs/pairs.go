// Package pairs is the position-pair rule of the controls. A flow row and a control row each name a (source, sink) pair by position. A
// control whose pair equals the pair of a flow row in the same file cannot be told from that flow row by a tool that reports positions
// only: a tool that finds the flow reports the control too. The rule is checked on the rows of one truth file.
package pairs

import (
	"fmt"
	"sort"
	"strings"
)

// Pair is the position of a source and the position of a sink, as the rows write them.
type Pair struct{ Source, Sink string }

// Row is the part of a flow row the rule reads.
type Row struct {
	ID   string
	Pair Pair
	Flow bool // a flow row (true) or a control (false)
}

// Shared returns the ids of the controls among rows whose pair equals the pair of a flow row, in the order of rows.
func Shared(rows []Row) []string {
	flows := map[Pair]bool{}
	for _, r := range rows {
		if r.Flow {
			flows[r.Pair] = true
		}
	}
	var ids []string
	for _, r := range rows {
		if !r.Flow && flows[r.Pair] {
			ids = append(ids, r.ID)
		}
	}
	return ids
}

// Check fails when a control shares its pair with a flow row; the error names every such control, sorted.
func Check(rows []Row) error {
	ids := Shared(rows)
	if len(ids) == 0 {
		return nil
	}
	sort.Strings(ids)
	return fmt.Errorf("controls with the (source, sink) positions of a flow row: %s", strings.Join(ids, ", "))
}

// reasonAxis maps the reason of a program control to the axis of the axes set that tests the same thing. A reason with no axis
// (sanitised) is absent.
var reasonAxis = map[string]string{
	"other-field":    "field",
	"overwritten":    "overwrite",
	"dead-branch":    "branch",
	"wrong-instance": "alloc",
	"other-request":  "ctx",
	"other-call":     "ctx",
	"other-element":  "index",
	"other-receiver": "recv",
	"other-closure":  "closure",
}

// Axis is the axis of a control's reason; ok is false for a reason that has none.
func Axis(reason string) (axis string, ok bool) {
	axis, ok = reasonAxis[reason]
	return
}
