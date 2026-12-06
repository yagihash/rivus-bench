package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The operator rows. The operator is && (the lexeme of the row's variant); the template
// only tells the operator classes apart. The right operand is a call, so that a run shows
// whether it was evaluated and in which order.
func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
	// Short-circuit: the right operand runs only if the left one does not decide the result.
	if rt.D() && right() {
		rt.T(2)
	} else {
		rt.T(3)
	}
	rt.T(9)
}

// right is 2 (so that `/`, `%` and the shifts are defined) or, for && and ||, the value
// of the second decision.
func right() bool {rt.P("fixture.go:21:6 right")
	rt.T(5)
	return rt.D()
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_then() {rt.P("fixture.go:28:6 flow_then")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = source()
	}
	sink(x)
}

func flow_skip() {rt.P("fixture.go:39:6 flow_skip")
	x := source()
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

func flow_short_circuit() {rt.P("fixture.go:50:6 flow_short_circuit")
	x := 10
	c := source()
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

func flow_then_string() {rt.P("fixture.go:61:6 flow_then_string")
	x := "c10"
	c := 30
	u := "c40"
	_ = u
	if c >= 0 && rt.D() {
		x = sourceString()
	}
	sinkString(x)
}

func flow_skip_string() {rt.P("fixture.go:72:6 flow_skip_string")
	x := sourceString()
	c := 30
	u := "c40"
	_ = u
	if c >= 0 && rt.D() {
		x = "c20"
	}
	sinkString(x)
}

func flow_short_circuit_string() {rt.P("fixture.go:83:6 flow_short_circuit_string")
	x := "c10"
	c := source()
	u := "c40"
	_ = u
	if c >= 0 && rt.D() {
		x = "c20"
	}
	sinkString(x)
}

func ctrl_1() {rt.P("fixture.go:94:6 ctrl_1")
	x := 10
	c := 30
	u := source()
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

func ctrl_2() {rt.P("fixture.go:105:6 ctrl_2")
	x := "c10"
	c := 30
	u := sourceString()
	_ = u
	if c >= 0 && rt.D() {
		x = "c20"
	}
	sinkString(x)
}

var flowVariants = map[string]func(){
	"flow_then": flow_then,
	"flow_skip": flow_skip,
	"flow_short_circuit": flow_short_circuit,
	"flow_then_string": flow_then_string,
	"flow_skip_string": flow_skip_string,
	"flow_short_circuit_string": flow_short_circuit_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
