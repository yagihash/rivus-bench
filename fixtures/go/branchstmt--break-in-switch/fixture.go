package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	for i := 0; i < 2; i++ {
		rt.T(2)
		switch {
		case rt.D():
			rt.T(3)
			if rt.D() {
				break // ends the switch only; the loop goes on
			}
			rt.T(4)
		default:
			rt.T(5)
		}
		rt.T(6)
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_switch_break_taken() {rt.P("fixture.go:26:6 flow_switch_break_taken")
	a := source()
	b := 20
	c := 30
	u := 40
	_ = u
	r := 0
	out := 0
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0:
			r = a
			if rt.D() {
				break
			}
			r = b
		}
		out = r
	}
	sink(out)
}

func flow_switch_break_not_taken() {rt.P("fixture.go:48:6 flow_switch_break_not_taken")
	a := 10
	b := source()
	c := 30
	u := 40
	_ = u
	r := 0
	out := 0
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0:
			r = a
			if rt.D() {
				break
			}
			r = b
		}
		out = r
	}
	sink(out)
}

func flow_switch_break_cond() {rt.P("fixture.go:70:6 flow_switch_break_cond")
	a := 10
	b := 20
	c := source()
	u := 40
	_ = u
	r := 0
	out := 0
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0:
			r = a
			if rt.D() {
				break
			}
			r = b
		}
		out = r
	}
	sink(out)
}

func flow_switch_break_taken_string() {rt.P("fixture.go:92:6 flow_switch_break_taken_string")
	a := sourceString()
	b := "c20"
	c := 30
	u := "c40"
	_ = u
	r := ""
	out := ""
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0:
			r = a
			if rt.D() {
				break
			}
			r = b
		}
		out = r
	}
	sinkString(out)
}

func flow_switch_break_not_taken_string() {rt.P("fixture.go:114:6 flow_switch_break_not_taken_string")
	a := "c10"
	b := sourceString()
	c := 30
	u := "c40"
	_ = u
	r := ""
	out := ""
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0:
			r = a
			if rt.D() {
				break
			}
			r = b
		}
		out = r
	}
	sinkString(out)
}

func flow_switch_break_cond_string() {rt.P("fixture.go:136:6 flow_switch_break_cond_string")
	a := "c10"
	b := "c20"
	c := source()
	u := "c40"
	_ = u
	r := ""
	out := ""
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0:
			r = a
			if rt.D() {
				break
			}
			r = b
		}
		out = r
	}
	sinkString(out)
}

func ctrl_1() {rt.P("fixture.go:158:6 ctrl_1")
	a := 10
	b := 20
	c := 30
	u := source()
	_ = u
	r := 0
	out := 0
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0:
			r = a
			if rt.D() {
				break
			}
			r = b
		}
		out = r
	}
	sink(out)
}

func ctrl_2() {rt.P("fixture.go:180:6 ctrl_2")
	a := "c10"
	b := "c20"
	c := 30
	u := sourceString()
	_ = u
	r := ""
	out := ""
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0:
			r = a
			if rt.D() {
				break
			}
			r = b
		}
		out = r
	}
	sinkString(out)
}

var flowVariants = map[string]func(){
	"flow_switch_break_taken": flow_switch_break_taken,
	"flow_switch_break_not_taken": flow_switch_break_not_taken,
	"flow_switch_break_cond": flow_switch_break_cond,
	"flow_switch_break_taken_string": flow_switch_break_taken_string,
	"flow_switch_break_not_taken_string": flow_switch_break_not_taken_string,
	"flow_switch_break_cond_string": flow_switch_break_cond_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
