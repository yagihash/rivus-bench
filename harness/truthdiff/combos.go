package truthdiff

import (
	"fmt"
	"sort"
	"strings"
)

// The combo kinds: the rows of combos/<lang>/truth/.
// They are optional: a tree with no combos has no rows, and its summary,
// digests and JSON are those of a tree before G13.
func init() {
	Register(Kind{
		Name:           "combo-flow",
		Read:           func(t Tree) ([]Row, error) { return readFlowAt(t, "combo-flow", "combos/", 4, "") },
		PositionFields: []string{"source", "sink", "hop_sites"},
		VerdictFields:  []string{"flow", "implicit", "type", "sink_type"},
		Optional:       true,
	})
	Register(Kind{
		Name:           "combo-ret-flow",
		Read:           func(t Tree) ([]Row, error) { return readFlowAt(t, "combo-ret-flow", "combos/", 5, "ret") },
		PositionFields: []string{"source", "sink", "hop_sites"},
		VerdictFields:  []string{"flow", "implicit", "type", "sink_type"},
		Optional:       true,
	})
	// G17: the xmod tree (combos/<lang>/xmod/truth/) holds the rows of the contexts xmod and xwork; the same fields are compared.
	Register(Kind{
		Name:           "combo-xmod-flow",
		Read:           func(t Tree) ([]Row, error) { return readFlowAt(t, "combo-xmod-flow", "combos/", 5, "xmod") },
		PositionFields: []string{"source", "sink", "hop_sites"},
		VerdictFields:  []string{"flow", "implicit", "type", "sink_type"},
		Optional:       true,
	})
	Register(Kind{
		Name:           "combo-xmod-calls",
		Read:           func(t Tree) ([]Row, error) { return readCallsAt(t, "combo-xmod-calls", "combos/", 5, "xmod") },
		Pair:           pairCalls,
		PositionFields: []string{"site", "callee", "stmt"},
		Optional:       true,
	})
	// G18: the async tree (combos/<lang>/async/truth/) holds the rows of the async contexts, in both directions (dir "ret" or none).
	Register(Kind{
		Name:           "combo-async-flow",
		Read:           func(t Tree) ([]Row, error) { return readFlowAt(t, "combo-async-flow", "combos/", 5, "async") },
		PositionFields: []string{"source", "sink", "hop_sites"},
		VerdictFields:  []string{"flow", "implicit", "type", "sink_type"},
		Optional:       true,
	})
	Register(Kind{
		Name:           "combo-async-calls",
		Read:           func(t Tree) ([]Row, error) { return readCallsAt(t, "combo-async-calls", "combos/", 5, "async") },
		Pair:           pairCalls,
		PositionFields: []string{"site", "callee", "stmt"},
		Optional:       true,
	})
	// G22: the dyn tree (combos/<lang>/dyn/truth/), the same shape as the async one.
	Register(Kind{
		Name:           "combo-dyn-flow",
		Read:           func(t Tree) ([]Row, error) { return readFlowAt(t, "combo-dyn-flow", "combos/", 5, "dyn") },
		PositionFields: []string{"source", "sink", "hop_sites"},
		VerdictFields:  []string{"flow", "implicit", "type", "sink_type"},
		Optional:       true,
	})
	Register(Kind{
		Name:           "combo-dyn-calls",
		Read:           func(t Tree) ([]Row, error) { return readCallsAt(t, "combo-dyn-calls", "combos/", 5, "dyn") },
		Pair:           pairCalls,
		PositionFields: []string{"site", "callee", "stmt"},
		Optional:       true,
	})
	Register(Kind{
		Name:           "combo-ret-calls",
		Read:           func(t Tree) ([]Row, error) { return readCallsAt(t, "combo-ret-calls", "combos/", 5, "ret") },
		Pair:           pairCalls,
		PositionFields: []string{"site", "callee", "stmt"},
		Optional:       true,
	})
	Register(Kind{
		Name:           "combo-calls",
		Read:           func(t Tree) ([]Row, error) { return readCallsAt(t, "combo-calls", "combos/", 4, "") },
		Pair:           pairCalls,
		PositionFields: []string{"site", "callee", "stmt"},
		Optional:       true,
	})
}

// splitHops moves the positions of the hops of a combo flow row out of the
// field "hops" into "hop_sites", so that a change of only them is "moved" and a
// change of an edge or a callee is not.
func splitHops(m map[string]any) {
	hops, ok := m["hops"].([]any)
	if !ok {
		return
	}
	var edges, sites []any
	for _, h := range hops {
		e, ok := h.(map[string]any)
		if !ok {
			edges = append(edges, h)
			continue
		}
		c := map[string]any{}
		for k, v := range e {
			if k == "site" {
				sites = append(sites, v)
			} else {
				c[k] = v
			}
		}
		edges = append(edges, c)
	}
	m["hops"], m["hop_sites"] = edges, sites
}

// comboCoverage reports whether a coverage row id is a combo cell: <lang>-<fixture>@<ctx>
// (G13), or <lang>-<fixture>@<ctx>:ret (G14, the return direction: ret is true).
func comboCoverage(id string) (ctx string, ret, ok bool) {
	_, ctx, ok = strings.Cut(id, "@")
	if c, found := strings.CutSuffix(ctx, ":ret"); found {
		ctx, ret = c, true
	}
	return ctx, ret, ok
}

// comboFields are the compared fields of a coverage cell of combos.
var comboFields = []string{"state", "reason", "reps", "flow_rows", "calls_rows"}

// fillCtx sets the context of the changes of combo rows (the pairing does not carry it).
func fillCtx(cs []Change, ctxs map[string]string) {
	for i := range cs {
		if ctx, ok := ctxs[cs[i].Kind+"\x00"+cs[i].Key]; ok {
			cs[i].Ctx = ctx
		} else if ctx, _, ok := comboCoverage(cs[i].Key); ok && cs[i].Kind == "coverage" {
			cs[i].Ctx = ctx
		}
	}
}

// ctxSummary is "closure: 357 rows" per context, one line each, for the rows
// of a group that have a context; "" when none has.
func ctxSummary(rows []Change) string {
	n := map[string]int{}
	var names []string
	for _, c := range rows {
		if c.Ctx == "" {
			continue
		}
		if n[c.Ctx] == 0 {
			names = append(names, c.Ctx)
		}
		n[c.Ctx]++
	}
	sort.Strings(names)
	var b strings.Builder
	for _, name := range names {
		fmt.Fprintf(&b, "%s: %d rows\n", name, n[name])
	}
	return b.String()
}

// The program kinds: the rows of programs/<lang>/truth/, optional as the combo kinds.
func init() {
	Register(Kind{
		Name:           "prog-flow",
		Read:           func(t Tree) ([]Row, error) { return readFlowAt(t, "prog-flow", "programs/", 4, "") },
		PositionFields: []string{"source", "sink", "hop_sites"},
		VerdictFields:  []string{"flow", "implicit", "type", "reason"},
		Optional:       true,
	})
	Register(Kind{
		Name:           "prog-calls",
		Read:           func(t Tree) ([]Row, error) { return readCallsAt(t, "prog-calls", "programs/", 4, "") },
		Pair:           pairCalls,
		PositionFields: []string{"site", "callee", "stmt"},
		Optional:       true,
	})
}
