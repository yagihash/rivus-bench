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

// FlowStrObs is FlowObs for the string sinks of the string variants (§4.3). A variant whose
// string sink was never called in any run may be missing.
type FlowStrObs map[string][][][]string

// Changes reports whether the sink's behaviour depends on the source's value: the set of
// sink traces differs between two source values. It never asks whether the source value
// arrived at the sink.
func Changes(perSource [][][]int) bool { return changes(perSource) }

// ChangesString is Changes for string sinks (§4.3).
func ChangesString(perSource [][][]string) bool { return changes(perSource) }

func changes[T int | string](perSource [][][]T) bool {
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
func sinkCalled[T int | string](perSource [][][]T) bool {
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
	return CheckFlowsTyped(id, m, obs, nil)
}

// CheckFlowsTyped is CheckFlows for a row that may have string variants (§4.3): the sink of a
// string variant (its sink type, not its source type) is compared in strs, the same way as an int sink in obs.
func CheckFlowsTyped(id string, m table.Meaning, obs FlowObs, strs FlowStrObs) error {
	var errs []string
	check := func(fn string, flow bool, typ string) {
		if msg := checkFlow(id, fn, flow, typ, obs, strs); msg != "" {
			errs = append(errs, msg)
		}
	}
	for _, f := range m.Flows {
		check(table.FuncName(f.ID), true, table.SinkType(f))
	}
	for _, c := range table.Controls(m) {
		check(c.Name, false, c.Sink)
	}
	if len(errs) > 0 {
		return fmt.Errorf("%s", strings.Join(errs, "\n"))
	}
	return nil
}

// checkFlow is the check of one variant fn (a flow or a control; typ is its sink type): "" when the run agrees, else the message.
func checkFlow(id, fn string, flow bool, typ string, obs FlowObs, strs FlowStrObs) string {
	per, ok := obs[fn]
	if !ok || len(per) != len(FlowSources) {
		return fmt.Sprintf("%s: %s was not run with %d source values", id, fn, len(FlowSources))
	}
	var called, changed bool
	if typ == table.TypeString {
		sp := strs[fn]
		if sp == nil { // no run recorded a string: the sink was never called
			sp = make([][][]string, len(FlowSources))
		}
		called, changed = sinkCalled(sp), ChangesString(sp)
	} else {
		called, changed = sinkCalled(per), Changes(per)
	}
	switch {
	case !flow && !called:
		return fmt.Sprintf("%s: %s is a control but its sink is never called, so it tests nothing", id, fn)
	case flow && !changed:
		return fmt.Sprintf("%s: %s is a flow but the sink's value never changes with the source's (fix the template's constants so that it is observable)", id, fn)
	case !flow && changed:
		return fmt.Sprintf("%s: %s is a control but the sink's value changes with the source's", id, fn)
	}
	return ""
}

// FreshFlows runs the variants of a fixture for the check (§4). A row whose meaning entry has fresh_process (§4.3) gets a process for
// each variant and source value, so that a lazy or package-level initializer runs again for every source value; any other row is run in
// one process for all variants and source values. The result has the shape of a single run.
func FreshFlows(l Lang, art string, m table.Meaning) (FlowObs, FlowStrObs, error) {
	if !m.FreshProcess {
		return l.Flows(art, FlowSources, "")
	}
	var names []string
	for _, f := range m.Flows {
		names = append(names, table.FuncName(f.ID))
	}
	for _, c := range table.Controls(m) {
		names = append(names, c.Name)
	}
	obs, strs := FlowObs{}, FlowStrObs{}
	for _, n := range names {
		sp := make([][][]string, len(FlowSources))
		rec := false
		for i, v := range FlowSources {
			o, s, err := l.Flows(art, []int{v}, n)
			if err != nil {
				return nil, nil, fmt.Errorf("%s (source %d): %w", n, v, err)
			}
			if len(o[n]) != 1 {
				return nil, nil, fmt.Errorf("%s (source %d): the fresh process did not report the variant", n, v)
			}
			obs[n] = append(obs[n], o[n][0])
			if len(s[n]) == 1 {
				sp[i], rec = s[n][0], true
			}
		}
		if rec {
			strs[n] = sp
		}
	}
	return obs, strs, nil
}
