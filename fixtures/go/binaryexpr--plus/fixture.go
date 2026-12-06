package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The operator rows. The operator is + (the lexeme of the row's variant); the template
// only tells the operator classes apart. The right operand is a call, so that a run shows
// whether it was evaluated and in which order.
func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
	// The operands are evaluated left to right; the result is the value of the mark.
	a := 6
	if rt.D() {
		a = 7
	}
	r := a +
		right()
	rt.T(100 + r)
	rt.T(9)
}

// right is 2 (so that `/`, `%` and the shifts are defined) or, for && and ||, the value
// of the second decision.
func right() int {rt.P("fixture.go:23:6 right")
	rt.T(5)
	return 2
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_left() {rt.P("fixture.go:30:6 flow_left")
	x := source()
	y := 20
	u := 30
	_ = u
	r := x + y
	sink(r)
}

func flow_right() {rt.P("fixture.go:39:6 flow_right")
	x := 10
	y := source()
	u := 30
	_ = u
	r := x + y
	sink(r)
}

func flow_left_string() {rt.P("fixture.go:48:6 flow_left_string")
	x := sourceString()
	y := "c20"
	u := "c30"
	_ = u
	r := x + y
	sinkString(r)
}

func flow_right_string() {rt.P("fixture.go:57:6 flow_right_string")
	x := "c10"
	y := sourceString()
	u := "c30"
	_ = u
	r := x + y
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:66:6 ctrl_1")
	x := 10
	y := 20
	u := source()
	_ = u
	r := x + y
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:75:6 ctrl_2")
	x := "c10"
	y := "c20"
	u := sourceString()
	_ = u
	r := x + y
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_left": flow_left,
	"flow_right": flow_right,
	"flow_left_string": flow_left_string,
	"flow_right_string": flow_right_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
