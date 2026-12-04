package truth

import (
	"testing"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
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
