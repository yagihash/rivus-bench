package truthdiff

import "strings"

// The axes kinds (G24): the rows of axes/<lang>/truth/, optional as the combo and program kinds. A flow row's id is
// <type>--flow or <type>--ctrl, its fixture <axis>--<variant>; the fields axis, variant and pair are compared (a change of one is
// `fields`, not a move). The calls rows are paired like the others.
func init() {
	Register(Kind{
		Name:           "axis-flow",
		Read:           func(t Tree) ([]Row, error) { return readFlowAt(t, "axis-flow", "axes/", 4, "") },
		PositionFields: []string{"source", "sink"},
		VerdictFields:  []string{"flow", "implicit", "type", "sink_type"},
		Optional:       true,
	})
	Register(Kind{
		Name:           "axis-calls",
		Read:           func(t Tree) ([]Row, error) { return readCallsAt(t, "axis-calls", "axes/", 4, "") },
		Pair:           pairCalls,
		PositionFields: []string{"site", "callee", "stmt"},
		Optional:       true,
	})
}

// axisCellFields are the compared fields of a coverage cell of the axes set.
var axisCellFields = []string{"state", "reason", "rows"}

// axisCoverage reports whether a change is a coverage cell of an axes fixture (id "<lang>-axis-<axis>--<variant>").
func axisCoverage(c Change) bool {
	return c.Kind == "coverage" && strings.HasPrefix(c.Key, c.Lang+"-axis-")
}

// isAxis reports whether a change is a row or a cell of the axes set.
func (c Change) isAxis() bool { return strings.HasPrefix(c.Kind, "axis-") || axisCoverage(c) }
