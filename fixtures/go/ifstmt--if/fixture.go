package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	if rt.D() {
		rt.T(2)
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_if_then() {rt.P("fixture.go:15:6 flow_if_then")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = source()
	}
	sink(x)
}

func flow_if_skip() {rt.P("fixture.go:26:6 flow_if_skip")
	x := source()
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

func flow_if_cond() {rt.P("fixture.go:37:6 flow_if_cond")
	x := 10
	c := source()
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

func flow_if_then_string() {rt.P("fixture.go:48:6 flow_if_then_string")
	x := "c10"
	c := 30
	u := "c40"
	_ = u
	if c >= 0 && rt.D() {
		x = sourceString()
	}
	sinkString(x)
}

func flow_if_skip_string() {rt.P("fixture.go:59:6 flow_if_skip_string")
	x := sourceString()
	c := 30
	u := "c40"
	_ = u
	if c >= 0 && rt.D() {
		x = "c20"
	}
	sinkString(x)
}

func flow_if_cond_string() {rt.P("fixture.go:70:6 flow_if_cond_string")
	x := "c10"
	c := source()
	u := "c40"
	_ = u
	if c >= 0 && rt.D() {
		x = "c20"
	}
	sinkString(x)
}

func ctrl_1() {rt.P("fixture.go:81:6 ctrl_1")
	x := 10
	c := 30
	u := source()
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

func ctrl_2() {rt.P("fixture.go:92:6 ctrl_2")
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
	"flow_if_then": flow_if_then,
	"flow_if_skip": flow_if_skip,
	"flow_if_cond": flow_if_cond,
	"flow_if_then_string": flow_if_then_string,
	"flow_if_skip_string": flow_if_skip_string,
	"flow_if_cond_string": flow_if_cond_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
