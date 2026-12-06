package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	for n := 0; n < 2 && rt.D(); n++ {
		rt.T(2)
		if rt.D() {
			rt.T(3)
			continue
		}
		rt.T(4)
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_continue_not_taken() {rt.P("fixture.go:20:6 flow_continue_not_taken")
	a := source()
	c := 30
	u := 40
	_ = u
	out := 20
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sink(out)
}

func flow_continue_always() {rt.P("fixture.go:35:6 flow_continue_always")
	a := 10
	c := 30
	u := 40
	_ = u
	out := source()
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sink(out)
}

func flow_continue_cond() {rt.P("fixture.go:50:6 flow_continue_cond")
	a := 10
	c := source()
	u := 40
	_ = u
	out := 20
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sink(out)
}

func flow_continue_not_taken_string() {rt.P("fixture.go:65:6 flow_continue_not_taken_string")
	a := sourceString()
	c := 30
	u := "c40"
	_ = u
	out := "c20"
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sinkString(out)
}

func flow_continue_always_string() {rt.P("fixture.go:80:6 flow_continue_always_string")
	a := "c10"
	c := 30
	u := "c40"
	_ = u
	out := sourceString()
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sinkString(out)
}

func flow_continue_cond_string() {rt.P("fixture.go:95:6 flow_continue_cond_string")
	a := "c10"
	c := source()
	u := "c40"
	_ = u
	out := "c20"
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sinkString(out)
}

func ctrl_1() {rt.P("fixture.go:110:6 ctrl_1")
	a := 10
	c := 30
	u := source()
	_ = u
	out := 20
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sink(out)
}

func ctrl_2() {rt.P("fixture.go:125:6 ctrl_2")
	a := "c10"
	c := 30
	u := sourceString()
	_ = u
	out := "c20"
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sinkString(out)
}

var flowVariants = map[string]func(){
	"flow_continue_not_taken": flow_continue_not_taken,
	"flow_continue_always": flow_continue_always,
	"flow_continue_cond": flow_continue_cond,
	"flow_continue_not_taken_string": flow_continue_not_taken_string,
	"flow_continue_always_string": flow_continue_always_string,
	"flow_continue_cond_string": flow_continue_cond_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
