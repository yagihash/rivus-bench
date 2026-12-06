package truth

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/table"
)

func TestChanges(t *testing.T) {
	same := [][][]int{{{20}}, {{20}}, {{20}}}
	if Changes(same) {
		t.Error("equal traces for every source value: no change")
	}
	if !Changes([][][]int{{{20}}, {{4}}, {{16}}}) {
		t.Error("different traces: change")
	}
	// the same set of traces in another order is no change; a branch only some values take is
	if Changes([][][]int{{{1}, {2}}, {{2}, {1}}, {{1}, {2}}}) {
		t.Error("run order must not matter")
	}
	if !Changes([][][]int{{{10}}, {{10}, {20}}, {{10}}}) {
		t.Error("a branch taken for one value only is a change")
	}
}

func TestCheckFlows(t *testing.T) {
	m := table.Meaning{Flows: []table.Flow{{ID: "a"}}}
	ok := FlowObs{"flow_a": {{{1}}, {{2}}, {{3}}, {{4}}}, "ctrl_1": {{{5}}, {{5}}, {{5}}, {{5}}}}
	if err := CheckFlows("f", m, ok); err != nil {
		t.Error(err)
	}
	collapsed := FlowObs{"flow_a": {{{20}}, {{20}}, {{20}}, {{20}}}, "ctrl_1": ok["ctrl_1"]}
	if err := CheckFlows("f", m, collapsed); err == nil || !strings.Contains(err.Error(), "flow_a is a flow") {
		t.Errorf("a flow that never changes the sink must fail: %v", err)
	}
	leaky := FlowObs{"flow_a": ok["flow_a"], "ctrl_1": {{{5}}, {{6}}, {{5}}, {{5}}}}
	if err := CheckFlows("f", m, leaky); err == nil || !strings.Contains(err.Error(), "ctrl_1 is a control") {
		t.Errorf("a control that changes the sink must fail: %v", err)
	}
	if err := CheckFlows("f", m, FlowObs{"flow_a": ok["flow_a"]}); err == nil {
		t.Error("a missing variant must fail")
	}
	noSink := FlowObs{"flow_a": ok["flow_a"], "ctrl_1": {{{}}, {{}}, {{}}, {{}}}}
	if err := CheckFlows("f", m, noSink); err == nil || !strings.Contains(err.Error(), "never called") {
		t.Errorf("a control whose sink is never called must fail: %v", err)
	}
	short := FlowObs{"flow_a": ok["flow_a"], "ctrl_1": {{{5}}, {{5}}, {{5}}}}
	if err := CheckFlows("f", m, short); err == nil || !strings.Contains(err.Error(), "not run with") {
		t.Errorf("a wrong number of source values must fail: %v", err)
	}
}

// A string flow is judged on its string sink, the same way as an int one (§4.3).
func TestCheckFlowsString(t *testing.T) {
	m := table.Meaning{Flows: []table.Flow{{ID: "a", Type: "string"}}}
	ints := FlowObs{"flow_a": {{{}}, {{}}, {{}}, {{}}}, "ctrl_1": {{{}}, {{}}, {{}}, {{}}}}
	good := FlowStrObs{"flow_a": {{{"src-1"}}, {{"src6"}}, {{"src-37"}}, {{"src1000"}}}, "ctrl_1": {{{"c"}}, {{"c"}}, {{"c"}}, {{"c"}}}}
	if err := CheckFlowsTyped("f", m, ints, good); err != nil {
		t.Error(err)
	}
	if !ChangesString([][][]string{{{"a"}}, {{"b"}}}) || ChangesString([][][]string{{{"a"}, {"b"}}, {{"b"}, {"a"}}}) {
		t.Error("ChangesString follows the rule of Changes")
	}
	constant := FlowStrObs{"flow_a": {{{"k"}}, {{"k"}}, {{"k"}}, {{"k"}}}, "ctrl_1": good["ctrl_1"]}
	if err := CheckFlowsTyped("f", m, ints, constant); err == nil || !strings.Contains(err.Error(), "flow_a is a flow but the sink's value never changes") {
		t.Errorf("a string flow whose sink is fed a constant must fail: %v", err)
	}
	leaky := FlowStrObs{"flow_a": good["flow_a"], "ctrl_1": {{{"c"}}, {{"d"}}, {{"c"}}, {{"c"}}}}
	if err := CheckFlowsTyped("f", m, ints, leaky); err == nil || !strings.Contains(err.Error(), "ctrl_1 is a control but the sink's value changes") {
		t.Errorf("a string control that changes the sink must fail: %v", err)
	}
	// no string was recorded for the variant: its sink was never called
	if err := CheckFlowsTyped("f", m, ints, FlowStrObs{"flow_a": good["flow_a"]}); err == nil || !strings.Contains(err.Error(), "never called") {
		t.Errorf("a string control whose sink is never called must fail: %v", err)
	}
	// the int traces do not count for a string variant
	if err := CheckFlowsTyped("f", m, FlowObs{"flow_a": {{{1}}, {{2}}, {{3}}, {{4}}}, "ctrl_1": ints["ctrl_1"]}, nil); err == nil {
		t.Error("an int sink of a string variant is not its sink")
	}
}

// TestFreshFlows: a fresh_process entry runs each variant with each source value in its own call, others in one call.
func TestFreshFlows(t *testing.T) {
	type call struct {
		sources int
		only    string
	}
	var calls []call
	l := Lang{Flows: func(_ string, sources []int, only string) (FlowObs, FlowStrObs, error) {
		calls = append(calls, call{len(sources), only})
		if only == "" {
			return FlowObs{"flow_a": {{{1}}, {{2}}, {{3}}, {{4}}}}, nil, nil
		}
		return FlowObs{only: {{{sources[0]}}}}, nil, nil
	}}
	m := table.Meaning{Flows: []table.Flow{{ID: "a"}}}
	if _, _, err := FreshFlows(l, "x", m); err != nil || len(calls) != 1 || calls[0] != (call{len(FlowSources), ""}) {
		t.Errorf("one call for all: %v %v", calls, err)
	}
	calls = nil
	m.FreshProcess = true
	obs, _, err := FreshFlows(l, "x", m)
	if err != nil || len(calls) != 2*len(FlowSources) {
		t.Fatalf("one call per variant and source value: %v %v", calls, err)
	}
	for _, c := range calls {
		if c.sources != 1 || c.only == "" {
			t.Errorf("a fresh call has one source value and a variant: %v", c)
		}
	}
	if err := CheckFlows("f", m, obs); err == nil || !strings.Contains(err.Error(), "ctrl_1 is a control") {
		t.Errorf("the combined result has the shape of one run (here the echoing control fails): %v", err) // flow_a follows the source, so it passes
	}
}
