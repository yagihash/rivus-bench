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

// A deferred Close gets no marker only when its receiver is bound to a file of os and to nothing else.
func TestGoDeferOSFileClose(t *testing.T) {
	const head = "package fixture\n\nimport (\n\t\"os\"\n\t\"sync\"\n)\n\n"
	for _, tc := range []struct {
		name, body, call string
		marker           bool
	}{
		{"Open", "func f() {\n\tr, _ := os.Open(p)\n\tdefer r.Close()\n}\n", "r.Close()", false},
		{"Create", "func f() {\n\tw, err := os.Create(p)\n\tdefer w.Close()\n}\n", "w.Close()", false},
		{"OpenFile", "func f() {\n\tvar w *os.File\n\tw, err = os.OpenFile(p, 0, 0)\n\tdefer w.Close()\n}\n", "w.Close()", false},
		{"var with value", "func f() {\n\tvar r, err = os.Open(p)\n\tdefer r.Close()\n}\n", "r.Close()", false},
		{"fixture type", "type T struct{}\n\nfunc (T) Close() {}\n\nfunc f() {\n\tr := T{}\n\tdefer r.Close()\n}\n", "r.Close()", true},
		{"assigned twice", "func f() {\n\tr, _ := os.Open(p)\n\tr = other()\n\tdefer r.Close()\n}\n", "r.Close()", true},
		{"second result", "func f() {\n\t_, r := os.Open(p)\n\tdefer r.Close()\n}\n", "r.Close()", true},
		{"also a parameter", "func f() {\n\tr, _ := os.Open(p)\n}\n\nfunc g(r T) {\n\tdefer r.Close()\n}\n", "r.Close()", true},
		{"also a var of another type", "var r T\n\nfunc f() {\n\tdefer r.Close()\n}\n\nfunc g() {\n\tr, _ := os.Open(p)\n}\n", "r.Close()", true},
		{"also a range variable", "func f() {\n\tr, _ := os.Open(p)\n\tfor _, r := range ts {\n\t\tdefer r.Close()\n\t}\n}\n", "r.Close()", true},
		{"os shadowed", "func f(os T) {\n\tr := os.Open(p)\n\tdefer r.Close()\n}\n", "r.Close()", true},
		{"field", "func f() {\n\tr, _ := os.Open(p)\n\tdefer s.r.Close()\n}\n", "s.r.Close()", true},
		{"another std method", "var mu sync.Mutex\n\nfunc f() {\n\tdefer mu.Unlock()\n}\n", "mu.Unlock()", true},
	} {
		out, _, err := Go([]byte(head + tc.body))
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		got := string(out)
		if marker := strings.Contains(got, "defer "+tc.call+"; defer rt.S("); marker != tc.marker {
			t.Errorf("%s: marker = %v, want %v:\n%s", tc.name, marker, tc.marker, got)
		}
	}
}

// A deferred sink or sinkString gets no marker only when it is the driver's: the file binds no such name.
func TestGoDeferSink(t *testing.T) {
	for _, tc := range []struct {
		name, body, call string
		marker           bool
	}{
		{"sink", "func f() {\n\tdefer sink(s)\n}\n", "sink(s)", false},
		{"sinkString", "func f() {\n\tdefer sinkString(s)\n}\n", "sinkString(s)", false},
		{"declared function", "func sink(int) {}\n\nfunc f() {\n\tdefer sink(s)\n}\n", "sink(s)", true},
		{"variable", "func f() {\n\tsink := g\n\tdefer sink(s)\n}\n", "sink(s)", true},
		{"package var", "var sink func(int)\n\nfunc f() {\n\tdefer sink(s)\n}\n", "sink(s)", true},
		{"parameter", "func f(sink func(int)) {\n\tdefer sink(s)\n}\n", "sink(s)", true},
		{"range variable", "func f() {\n\tfor _, sink := range gs {\n\t\tdefer sink(s)\n\t}\n}\n", "sink(s)", true},
		{"dot import", "import . \"strings\"\n\nfunc f() {\n\tdefer sink(s)\n}\n", "sink(s)", true},
		{"method", "func f() {\n\tdefer t.sink(s)\n}\n", "t.sink(s)", true},
		{"another function", "func f() {\n\tdefer g(s)\n}\n", "g(s)", true},
	} {
		out, _, err := Go([]byte("package fixture\n\n" + tc.body))
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		got := string(out)
		if marker := strings.Contains(got, "defer "+tc.call+"; defer rt.S("); marker != tc.marker {
			t.Errorf("%s: marker = %v, want %v:\n%s", tc.name, marker, tc.marker, got)
		}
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
