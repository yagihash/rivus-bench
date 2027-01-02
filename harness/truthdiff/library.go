package truthdiff

import "strings"

// The library kind: the rows of library/<lang>/truth/, optional as the codegen kinds. A flow row's id is <type>--<unit> (flow, ctrl,
// ctrl2 or shut) and its fixture is <way>--<placement>. The rows have the base fields only, and the set has no calls truth.
func init() {
	Register(Kind{
		Name:           "library-flow",
		Read:           func(t Tree) ([]Row, error) { return readFlowAt(t, "library-flow", "library/", 4, "") },
		PositionFields: []string{"source", "sink"},
		VerdictFields:  flowVerdictFields,
		Optional:       true,
	})
}

// libraryCoverage reports whether a change is a coverage cell of a library fixture (id "<lang>-library-<way>--<placement>").
func libraryCoverage(c Change) bool {
	return c.Kind == "coverage" && strings.HasPrefix(c.Key, c.Lang+"-library-")
}

// isLibrary reports whether a change is a row or a cell of the library set.
func (c Change) isLibrary() bool { return strings.HasPrefix(c.Kind, "library-") || libraryCoverage(c) }
