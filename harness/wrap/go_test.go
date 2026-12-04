package wrap

import (
	"strings"
	"testing"
)

const goPlain = `package fixture

func f() {rt.P("fixture.go:3:6 f")
	rt.T(1)
	for range seq {rt.PB("fixture.go:5:12 range-body")
		rt.T(2)
	}
	g := func() {rt.P("fixture.go:8:8 func-lit")
		h(1)
	}
	g()
}
`

func TestGo(t *testing.T) {
	out, m, err := Go([]byte(goPlain))
	if err != nil {
		t.Fatal(err)
	}
	got := string(out)
	for _, w := range []string{`func f() {defer rt.P("fixture.go:3:6 f")()`, `{rt.PB("fixture.go:5:12 range-body")` + "\n", `func() {defer rt.P("fixture.go:8:8 func-lit")()`} {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q in\n%s", w, got)
		}
	}
	if strings.Count(got, "defer ") != 2 || strings.Count(got, "\n") != strings.Count(goPlain, "\n") {
		t.Errorf("unexpected wrapper:\n%s", got)
	}
	// the code on other lines does not move, and neither does the code of a probe's line
	if col, err := m.Back(9, 3); err != nil || col != 3 {
		t.Errorf("Back = %d, %v", col, err)
	}
	if _, err := m.Back(3, strings.Index(strings.Split(got, "\n")[2], "defer ")+2); err == nil {
		t.Error("a position inside the added defer was mapped")
	}
}
