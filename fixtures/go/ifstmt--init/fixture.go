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

func flow_init_then_string() {rt.P("fixture.go:53:6 flow_init_then_string")
	u := "c40"
	_ = u
	r := ""
	if v := 30; v >= 0 && rt.D() {
		r = sourceString()
	} else {
		r = "c20"
	}
	sinkString(r)
}

func flow_init_else_string() {rt.P("fixture.go:65:6 flow_init_else_string")
	u := "c40"
	_ = u
	r := ""
	if v := 30; v >= 0 && rt.D() {
		r = "c10"
	} else {
		r = sourceString()
	}
	sinkString(r)
}

func flow_init_cond_string() {rt.P("fixture.go:77:6 flow_init_cond_string")
	u := "c40"
	_ = u
	r := ""
	if v := source(); v >= 0 && rt.D() {
		r = "c10"
	} else {
		r = "c20"
	}
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:89:6 ctrl_1")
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

func ctrl_2() {rt.P("fixture.go:101:6 ctrl_2")
	u := sourceString()
	_ = u
	r := ""
	if v := 30; v >= 0 && rt.D() {
		r = "c10"
	} else {
		r = "c20"
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_init_then": flow_init_then,
	"flow_init_else": flow_init_else,
	"flow_init_cond": flow_init_cond,
	"flow_init_then_string": flow_init_then_string,
	"flow_init_else_string": flow_init_else_string,
	"flow_init_cond_string": flow_init_cond_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
