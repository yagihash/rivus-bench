package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	if rt.D() {
		goto skip
	}
	rt.T(2)
skip:
	rt.T(3)
	n := 0
again:
	rt.T(4)
	n++
	if n < 2 && rt.D() {
		goto again
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_goto_not_taken() {rt.P("fixture.go:25:6 flow_goto_not_taken")
	a := source()
	c := 30
	u := 40
	_ = u
	r := 20
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	sink(r)
}

func flow_goto_taken() {rt.P("fixture.go:39:6 flow_goto_taken")
	a := 10
	c := 30
	u := 40
	_ = u
	r := source()
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	sink(r)
}

func flow_goto_cond() {rt.P("fixture.go:53:6 flow_goto_cond")
	a := 10
	c := source()
	u := 40
	_ = u
	r := 20
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	sink(r)
}

func flow_goto_not_taken_string() {rt.P("fixture.go:67:6 flow_goto_not_taken_string")
	a := sourceString()
	c := 30
	u := "c40"
	_ = u
	r := "c20"
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	sinkString(r)
}

func flow_goto_taken_string() {rt.P("fixture.go:81:6 flow_goto_taken_string")
	a := "c10"
	c := 30
	u := "c40"
	_ = u
	r := sourceString()
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	sinkString(r)
}

func flow_goto_cond_string() {rt.P("fixture.go:95:6 flow_goto_cond_string")
	a := "c10"
	c := source()
	u := "c40"
	_ = u
	r := "c20"
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:109:6 ctrl_1")
	a := 10
	c := 30
	u := source()
	_ = u
	r := 20
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:123:6 ctrl_2")
	a := "c10"
	c := 30
	u := sourceString()
	_ = u
	r := "c20"
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_goto_not_taken": flow_goto_not_taken,
	"flow_goto_taken": flow_goto_taken,
	"flow_goto_cond": flow_goto_cond,
	"flow_goto_not_taken_string": flow_goto_not_taken_string,
	"flow_goto_taken_string": flow_goto_taken_string,
	"flow_goto_cond_string": flow_goto_cond_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
