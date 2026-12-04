package truth

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/yagihash/rivus-bench/harness/table"
)

// FlowSources are the values source() returns, one run set of a variant per value (§4).
// They differ in their bits, so that common operators do not collapse them (`-1 & 20` and
// `-2 & 20` are both 20), and they are on both sides of 0, so that a condition `c >= 0`
// has both outcomes. They are recorded in _meta.json (flow_sources).
var FlowSources = []int{-1, 6, -37, 1000}

// FlowObs is what a language's driver reports for a fixture: per variant function, one
// entry per FlowSources value, each the sink traces of that value's runs (one list of the
// values the sink received per run, in the order of the decision sequences).
type FlowObs map[string][][][]int

// Changes reports whether the sink's behaviour depends on the source's value: the set of
// sink traces differs between two source values. It never asks whether the source value
// arrived at the sink.
func Changes(perSource [][][]int) bool {
	var first string
	for i, traces := range perSource {
		set := map[string]bool{}
		for _, t := range traces {
			b, _ := json.Marshal(t)
			set[string(b)] = true
		}
		var keys []string
		for k := range set {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		k := strings.Join(keys, ";")
		if i == 0 {
			first = k
		} else if k != first {
			return true
		}
	}
	return false
}

// sinkCalled reports whether the sink was called in any run for any source value.
func sinkCalled(perSource [][][]int) bool {
	for _, traces := range perSource {
		for _, t := range traces {
			if len(t) > 0 {
				return true
			}
		}
	}
	return false
}

// CheckFlows checks the meaning table of one row against the run (§4): a flow variant whose
// sink never changes with the source's value, or a control whose sink does, is an error.
func CheckFlows(id string, m table.Meaning, obs FlowObs) error {
	var errs []string
	check := func(fn string, flow bool) {
		per, ok := obs[fn]
		switch {
		case !ok || len(per) != len(FlowSources):
			errs = append(errs, fmt.Sprintf("%s: %s was not run with %d source values", id, fn, len(FlowSources)))
		case !flow && !sinkCalled(per):
			errs = append(errs, fmt.Sprintf("%s: %s is a control but its sink is never called, so it tests nothing", id, fn))
		case flow && !Changes(per):
			errs = append(errs, fmt.Sprintf("%s: %s is a flow but the sink's value never changes with the source's (fix the template's constants so that it is observable)", id, fn))
		case !flow && Changes(per):
			errs = append(errs, fmt.Sprintf("%s: %s is a control but the sink's value changes with the source's", id, fn))
		}
	}
	for _, f := range m.Flows {
		check(table.FuncName(f.ID), true)
	}
	check(table.CtrlName, false)
	if len(errs) > 0 {
		return fmt.Errorf("%s", strings.Join(errs, "\n"))
	}
	return nil
}
