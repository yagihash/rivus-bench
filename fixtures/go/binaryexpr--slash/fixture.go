package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The operator rows. The operator is / (the lexeme of the row's variant); the template
// only tells the operator classes apart. The right operand is a call, so that a run shows
// whether it was evaluated and in which order.
func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
	// The operands are evaluated left to right; the result is the value of the mark.
	a := 6
	if rt.D() {
		a = 7
	}
	r := a /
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
	x := source() * 1000
	y := 20
	u := 30
	_ = u
	r := x / y
	sink(r)
}

func flow_right() {rt.P("fixture.go:39:6 flow_right")
	x := 10 * 1000
	y := source()
	u := 30
	_ = u
	r := x / y
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:48:6 ctrl_1")
	x := 10 * 1000
	y := 20
	u := source()
	_ = u
	r := x / y
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_left": flow_left,
	"flow_right": flow_right,
	"ctrl_1": ctrl_1,
}
