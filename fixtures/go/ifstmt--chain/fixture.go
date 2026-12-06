package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	if rt.D() {
		rt.T(2)
	} else if rt.D() {
		rt.T(3)
	} else {
		rt.T(4)
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_chain_first() {rt.P("fixture.go:19:6 flow_chain_first")
	c := 40
	u := 50
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = source()
	} else if rt.D() {
		r = 20
	} else {
		r = 30
	}
	sink(r)
}

func flow_chain_second() {rt.P("fixture.go:34:6 flow_chain_second")
	c := 40
	u := 50
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else if rt.D() {
		r = source()
	} else {
		r = 30
	}
	sink(r)
}

func flow_chain_last() {rt.P("fixture.go:49:6 flow_chain_last")
	c := 40
	u := 50
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else if rt.D() {
		r = 20
	} else {
		r = source()
	}
	sink(r)
}

func flow_chain_cond() {rt.P("fixture.go:64:6 flow_chain_cond")
	c := source()
	u := 50
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else if rt.D() {
		r = 20
	} else {
		r = 30
	}
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:79:6 ctrl_1")
	c := 40
	u := source()
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else if rt.D() {
		r = 20
	} else {
		r = 30
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_chain_first": flow_chain_first,
	"flow_chain_second": flow_chain_second,
	"flow_chain_last": flow_chain_last,
	"flow_chain_cond": flow_chain_cond,
	"ctrl_1": ctrl_1,
}
