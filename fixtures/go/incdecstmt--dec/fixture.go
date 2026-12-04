package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	x := 0
	x--
	if rt.D() {
		x--
	}
	rt.T(10 + x)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_step() {rt.P("fixture.go:17:6 flow_step")
	x := source()
	y := 20
	_ = y
	x--
	sink(x)
}

func ctrl_1() {rt.P("fixture.go:25:6 ctrl_1")
	x := 10
	y := source()
	_ = y
	x--
	sink(x)
}

var flowVariants = map[string]func(){
	"flow_step": flow_step,
	"ctrl_1": ctrl_1,
}
