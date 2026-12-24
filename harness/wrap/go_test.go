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

func TestGoMarkers(t *testing.T) {
	src := "package fixture\n\nfunc f() {rt.P(\"a\")\n\tdefer g()\n\tgo func() {rt.P(\"b\")\n\t\th(1)\n\t}()\n\tdefer func() {\n\t}()\n}\n"
	out, m, err := Go([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	got := string(out)
	for _, w := range []string{"\tdefer g(); defer rt.S(4)\n", "\trt.G(5); go func() {defer rt.P(\"b\")()\n", "\t}(); defer rt.S(8)\n"} {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q in\n%s", w, got)
		}
	}
	if strings.Count(got, "\n") != strings.Count(src, "\n") {
		t.Error("a line was added")
	}
	// the "go" keyword is at column 2 of the committed line and 11 of the copy
	if col, err := m.Back(5, 11); err != nil || col != 2 {
		t.Errorf("Back = %d, %v", col, err)
	}
	if _, err := m.Back(5, 3); err == nil {
		t.Error("a position inside rt.G was mapped")
	}
}

func TestGoSelectEmpty(t *testing.T) {
	src := "package fixture\n\nfunc f() {rt.P(\"a\")\n\tselect {}\n}\n\nfunc g(c chan int) {rt.P(\"b\")\n\tselect {\n\tcase <-c:\n\t}\n}\n"
	out, _, err := Go([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if got := string(out); strings.Count(got, "rt.B()") != 1 || !strings.Contains(got, "\trt.B(); select {}\n") {
		t.Errorf("only select {} gets the marker:\n%s", got)
	}
}

func TestGoDeferPullStopHasNoMarker(t *testing.T) {
	src := "package fixture\n\nfunc f() {rt.P(\"a\")\n\tnext, stop := iter.Pull(xs)\n\tdefer stop()\n\tdefer g()\n\t_ = next\n}\n"
	out, _, err := Go([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	got := string(out)
	if strings.Contains(got, "defer stop(); defer rt.S") {
		t.Errorf("a marker follows the deferred stop:\n%s", got)
	}
	if !strings.Contains(got, "defer g(); defer rt.S(6)") {
		t.Errorf("the marker of a fixture call is gone:\n%s", got)
	}
}

// Each call of a shared line gets a line of its own around its parenthesis; the calls of rt, of defer and of go, and a
// line with one call or too many, stay as they are.
func TestGoSharedLine(t *testing.T) {
	src := "package main\n\nfunc f() {\n\tg(h(1))\n\tg(rt.D())\n\tdefer g(h())\n}\n"
	got, _, err := Go([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"\tg/*line :65540:3*/(/*line :4:4*/h/*line :131076:5*/(/*line :4:6*/1))\n",
		"\tg(rt.D())\n",
		"\tdefer g(h()); defer rt.S(6)\n",
	} {
		if !strings.Contains(string(got), want) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
	many := "package main\n\nfunc f() {\n\t" + strings.Repeat("g(); ", maxCalls+1) + "\n}\n"
	if got, _, err := Go([]byte(many)); err != nil || string(got) != many {
		t.Errorf("%d calls on a line: %v\n%s", maxCalls+1, err, got)
	}
}
