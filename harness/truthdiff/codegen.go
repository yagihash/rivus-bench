package truthdiff

import "strings"

// The codegen kinds (G29): the rows of codegen/<lang>/truth/, optional as the axes kinds. A flow row's id is <type>--flow, <type>--ctrl
// or, for a keyed shape, <type>--<key>--flow; its fixture is <shape>--<mechanism>. The fields shape, mechanism, pair and key are compared
// (a change of one is `fields`, not a move), and `gen`, the position of the generated code, moves with the source and the sink. The
// calls rows are paired like the others.
func init() {
	Register(Kind{
		Name:           "codegen-flow",
		Read:           func(t Tree) ([]Row, error) { return readFlowAt(t, "codegen-flow", "codegen/", 4, "") },
		PositionFields: []string{"source", "sink", "gen"},
		VerdictFields:  flowVerdictFields,
		Optional:       true,
	})
	Register(Kind{
		Name:           "codegen-calls",
		Read:           func(t Tree) ([]Row, error) { return readCallsAt(t, "codegen-calls", "codegen/", 4, "") },
		Pair:           pairCalls,
		PositionFields: []string{"site", "callee", "stmt"},
		Optional:       true,
	})
}

// codegenCoverage reports whether a change is a coverage cell of a codegen fixture (id "<lang>-codegen-<shape>--<mechanism>").
func codegenCoverage(c Change) bool {
	return c.Kind == "coverage" && strings.HasPrefix(c.Key, c.Lang+"-codegen-")
}

// isCodegen reports whether a change is a row or a cell of the codegen set.
func (c Change) isCodegen() bool { return strings.HasPrefix(c.Kind, "codegen-") || codegenCoverage(c) }
