package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	for n := 0; n < 2 && rt.D(); n++ {
		rt.T(2)
		if rt.D() {
			rt.T(3)
			break
		}
		rt.T(4)
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_break_taken() {rt.P("fixture.go:20:6 flow_break_taken")
	a := source()
	b := 20
	c := 30
	u := 40
	_ = u
	r := 0
	for i := 0; i < 2; i++ {
		r = a
		if c >= 0 && rt.D() {
			break
		}
		r = b
	}
	sink(r)
}

func flow_break_not_taken() {rt.P("fixture.go:37:6 flow_break_not_taken")
	a := 10
	b := source()
	c := 30
	u := 40
	_ = u
	r := 0
	for i := 0; i < 2; i++ {
		r = a
		if c >= 0 && rt.D() {
			break
		}
		r = b
	}
	sink(r)
}

func flow_break_cond() {rt.P("fixture.go:54:6 flow_break_cond")
	a := 10
	b := 20
	c := source()
	u := 40
	_ = u
	r := 0
	for i := 0; i < 2; i++ {
		r = a
		if c >= 0 && rt.D() {
			break
		}
		r = b
	}
	sink(r)
}

func flow_break_taken_string() {rt.P("fixture.go:71:6 flow_break_taken_string")
	a := sourceString()
	b := "c20"
	c := 30
	u := "c40"
	_ = u
	r := ""
	for i := 0; i < 2; i++ {
		r = a
		if c >= 0 && rt.D() {
			break
		}
		r = b
	}
	sinkString(r)
}

func flow_break_not_taken_string() {rt.P("fixture.go:88:6 flow_break_not_taken_string")
	a := "c10"
	b := sourceString()
	c := 30
	u := "c40"
	_ = u
	r := ""
	for i := 0; i < 2; i++ {
		r = a
		if c >= 0 && rt.D() {
			break
		}
		r = b
	}
	sinkString(r)
}

func flow_break_cond_string() {rt.P("fixture.go:105:6 flow_break_cond_string")
	a := "c10"
	b := "c20"
	c := source()
	u := "c40"
	_ = u
	r := ""
	for i := 0; i < 2; i++ {
		r = a
		if c >= 0 && rt.D() {
			break
		}
		r = b
	}
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:122:6 ctrl_1")
	a := 10
	b := 20
	c := 30
	u := source()
	_ = u
	r := 0
	for i := 0; i < 2; i++ {
		r = a
		if c >= 0 && rt.D() {
			break
		}
		r = b
	}
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:139:6 ctrl_2")
	a := "c10"
	b := "c20"
	c := 30
	u := sourceString()
	_ = u
	r := ""
	for i := 0; i < 2; i++ {
		r = a
		if c >= 0 && rt.D() {
			break
		}
		r = b
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_break_taken": flow_break_taken,
	"flow_break_not_taken": flow_break_not_taken,
	"flow_break_cond": flow_break_cond,
	"flow_break_taken_string": flow_break_taken_string,
	"flow_break_not_taken_string": flow_break_not_taken_string,
	"flow_break_cond_string": flow_break_cond_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
