package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	x := 1
	if rt.D() {
		x := 2
		rt.T(10 + x)
	}
	rt.T(10 + x)
	if x := shadow(); x > 0 {
		rt.T(30 + x)
	}
	rt.T(10 + x)
}

func shadow() int {rt.P("fixture.go:19:6 shadow")
	rt.T(5)
	return 3
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_outer() {rt.P("fixture.go:26:6 flow_outer")
	x := source()
	if rt.D() {
		x := 20
		_ = x
	}
	sink(x)
}

func flow_outer_string() {rt.P("fixture.go:35:6 flow_outer_string")
	x := sourceString()
	if rt.D() {
		x := "c20"
		_ = x
	}
	sinkString(x)
}

func ctrl_1() {rt.P("fixture.go:44:6 ctrl_1")
	x := 10
	if rt.D() {
		x := source()
		_ = x
	}
	sink(x)
}

func ctrl_2() {rt.P("fixture.go:53:6 ctrl_2")
	x := "c10"
	if rt.D() {
		x := sourceString()
		_ = x
	}
	sinkString(x)
}

var flowVariants = map[string]func(){
	"flow_outer": flow_outer,
	"flow_outer_string": flow_outer_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
