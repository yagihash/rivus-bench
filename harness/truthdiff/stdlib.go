package truthdiff

import "strings"

// The stdlib kinds (G16): the rows of stdlib/<lang>/truth/, one file per std kind
// (strings, format, encoding, errors). The key is (lang, kind, id), where the
// id names the function. They are optional: a tree without stdlib/ has no rows,
// and its summary and digests are unchanged. The row fields std_func, std_kind,
// std_pkg and verbatim are compared as fields; carry is a verdict.
func init() {
	Register(Kind{
		Name:           "std-flow",
		Read:           func(t Tree) ([]Row, error) { return readFlowAt(t, "std-flow", "stdlib/", 4, "") },
		PositionFields: []string{"source", "sink", "hop_sites"},
		VerdictFields:  []string{"flow", "implicit", "type", "sink_type", "carry"},
		Optional:       true,
	})
	Register(Kind{
		Name:           "std-calls",
		Read:           func(t Tree) ([]Row, error) { return readCallsAt(t, "std-calls", "stdlib/", 4, "") },
		Pair:           pairCalls,
		PositionFields: []string{"site", "callee", "stmt"},
		Optional:       true,
	})
}

// stdCoverage reports whether a coverage row is a stdlib cell "<lang>-std-<kind>--<func>".
func stdCoverage(c Change) bool {
	return c.Kind == "coverage" && strings.HasPrefix(c.Key, c.Lang+"-std-")
}

// stdStructure is the structural reason of an added stdlib row: a language that
// had no stdlib before gets a new program; a function added to a kind fixture
// that existed is a new variant.
func stdStructure(c Change, oldFix map[string]bool) string {
	if !oldFix["stdlib/"+c.Lang+"/"] || c.Kind == "coverage" || !oldFix["stdlib/"+c.Lang+"/"+c.Fixture] {
		return NewProgram
	}
	return NewVariant
}
