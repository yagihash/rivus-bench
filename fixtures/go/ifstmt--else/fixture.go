package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	if rt.D() {
		rt.T(2)
	} else {
		rt.T(3)
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_else_then() {rt.P("fixture.go:17:6 flow_else_then")
	c := 30
	u := 40
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = source()
	} else {
		r = 20
	}
	sink(r)
}

func flow_else_else() {rt.P("fixture.go:30:6 flow_else_else")
	c := 30
	u := 40
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else {
		r = source()
	}
	sink(r)
}

func flow_else_cond() {rt.P("fixture.go:43:6 flow_else_cond")
	c := source()
	u := 40
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
}

func flow_else_then_string() {rt.P("fixture.go:56:6 flow_else_then_string")
	c := 30
	u := "c40"
	_ = u
	r := ""
	if c >= 0 && rt.D() {
		r = sourceString()
	} else {
		r = "c20"
	}
	sinkString(r)
}

func flow_else_else_string() {rt.P("fixture.go:69:6 flow_else_else_string")
	c := 30
	u := "c40"
	_ = u
	r := ""
	if c >= 0 && rt.D() {
		r = "c10"
	} else {
		r = sourceString()
	}
	sinkString(r)
}

func flow_else_cond_string() {rt.P("fixture.go:82:6 flow_else_cond_string")
	c := source()
	u := "c40"
	_ = u
	r := ""
	if c >= 0 && rt.D() {
		r = "c10"
	} else {
		r = "c20"
	}
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:95:6 ctrl_1")
	c := 30
	u := source()
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:108:6 ctrl_2")
	c := 30
	u := sourceString()
	_ = u
	r := ""
	if c >= 0 && rt.D() {
		r = "c10"
	} else {
		r = "c20"
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_else_then": flow_else_then,
	"flow_else_else": flow_else_else,
	"flow_else_cond": flow_else_cond,
	"flow_else_then_string": flow_else_then_string,
	"flow_else_else_string": flow_else_else_string,
	"flow_else_cond_string": flow_else_cond_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
