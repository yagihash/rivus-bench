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
