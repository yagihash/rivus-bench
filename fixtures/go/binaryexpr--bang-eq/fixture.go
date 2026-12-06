package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The operator rows. The operator is != (the lexeme of the row's variant); the template
// only tells the operator classes apart. The right operand is a call, so that a run shows
// whether it was evaluated and in which order.
func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
	// The left operand is 1, 2 or 3 and the right one 2: both outcomes of every comparison.
	a := 2
	if rt.D() {
		a = 1
	} else if rt.D() {
		a = 3
	}
	if a != right() {
		rt.T(2)
	} else {
		rt.T(3)
	}
	rt.T(9)
}

// right is 2 (so that `/`, `%` and the shifts are defined) or, for && and ||, the value
// of the second decision.
func right() int {rt.P("fixture.go:27:6 right")
	rt.T(5)
	return 2
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowKeyint(v int) int {rt.P("fixture.go:34:6 flowKeyint")
	return v & 1
}

func flowKeystring(v string) string {rt.P("fixture.go:38:6 flowKeystring")
	n := len(v) - 1
	return v[n:]
}

func flow_left() {rt.P("fixture.go:43:6 flow_left")
	x0 := source()
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := 30
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func flow_right() {rt.P("fixture.go:57:6 flow_right")
	x0 := 10
	y0 := source()
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := 30
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func flow_left_string() {rt.P("fixture.go:71:6 flow_left_string")
	x0 := sourceString()
	y0 := "c20"
	x := flowKeystring(x0)
	y := flowKeystring(y0)
	u := "c30"
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func flow_right_string() {rt.P("fixture.go:85:6 flow_right_string")
	x0 := "c10"
	y0 := sourceString()
	x := flowKeystring(x0)
	y := flowKeystring(y0)
	u := "c30"
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:99:6 ctrl_1")
	x0 := 10
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := source()
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:113:6 ctrl_2")
	x0 := "c10"
	y0 := "c20"
	x := flowKeystring(x0)
	y := flowKeystring(y0)
	u := sourceString()
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_left": flow_left,
	"flow_right": flow_right,
	"flow_left_string": flow_left_string,
	"flow_right_string": flow_right_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
