package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	if v := rt.D(); v {
		rt.T(2)
	} else {
		rt.T(3)
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_init_then() {rt.P("fixture.go:17:6 flow_init_then")
	u := 40
	_ = u
	r := 0
	if v := 30; v >= 0 && rt.D() {
		r = source()
	} else {
		r = 20
	}
	sink(r)
}

func flow_init_else() {rt.P("fixture.go:29:6 flow_init_else")
	u := 40
	_ = u
	r := 0
	if v := 30; v >= 0 && rt.D() {
		r = 10
	} else {
		r = source()
	}
	sink(r)
}

func flow_init_cond() {rt.P("fixture.go:41:6 flow_init_cond")
	u := 40
	_ = u
	r := 0
	if v := source(); v >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:53:6 ctrl_1")
	u := source()
	_ = u
	r := 0
	if v := 30; v >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_init_then": flow_init_then,
	"flow_init_else": flow_init_else,
	"flow_init_cond": flow_init_cond,
	"ctrl_1": ctrl_1,
}
