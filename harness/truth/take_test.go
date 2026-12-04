package truth

import (
	"strings"
	"testing"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"github.com/yagihash/rivus-bench/harness/table"
	"github.com/yagihash/rivus-bench/harness/wrap"
)

// TestMapBack: a call site after text the wrapper added on its line is reported at the
// column of the committed fixture; calls on other lines, the driver's call and a Go call
// without a column stay as they are.
func TestMapBack(t *testing.T) {
	_, m, err := wrap.Apply([]byte("int f() => g(1);\nint h() => 2;\n"), []wrap.Edit{{Line: 1, Off: 11, Text: "px(p('f'), () => "}, {Line: 1, Off: 15, Text: ")"}})
	if err != nil {
		t.Fatal(err)
	}
	runs := []rt.Run{{Calls: []rt.Call{
		{File: "fixture.dart", Line: 1, Col: 12 + len("px(p('f'), () => "), Callee: "g"},
		{File: "fixture.dart", Line: 2, Col: 5, Callee: "h"},
		{File: "fixture.go", Line: 1, Col: 0, Callee: "k"},
		{Callee: "main"},
	}}}
	if err := MapBack(runs, m); err != nil {
		t.Fatal(err)
	}
	var got []int
	for _, c := range runs[0].Calls {
		got = append(got, c.Col)
	}
	if want := []int{12, 5, 0, 0}; len(got) != 4 || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] || got[3] != want[3] {
		t.Errorf("cols %v, want %v", got, want)
	}
	runs[0].Calls[0].Col = 13 // inside the added text
	if MapBack(runs, m) == nil {
		t.Error("a column inside the wrapper's text was mapped")
	}
	if err := MapBack(runs, nil); err != nil {
		t.Error(err)
	}
}

func TestCheckReady(t *testing.T) {
	row := table.Row{State: "nondeterministic", Ready: []int{1, 2}}
	run := func(n ...int) []rt.Run { return []rt.Run{{Chose: n}} }
	if err := CheckReady("x", row, run(1, 2)); err != nil {
		t.Error(err)
	}
	if err := CheckReady("x", row, run(1, 3)); err == nil || !strings.Contains(err.Error(), "case 3") {
		t.Errorf("a case outside the ready set: %v", err)
	}
	if err := CheckReady("x", row, run()); err == nil {
		t.Error("no recorded choice must fail")
	}
	if err := CheckReady("x", table.Row{}, run()); err != nil {
		t.Errorf("no ready set, no check: %v", err)
	}
}
