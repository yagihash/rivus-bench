package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
outer:
	for i := 0; i < 2; i++ {
		rt.T(2)
		for j := 0; j < 2; j++ {
			rt.T(3)
			if rt.D() {
				break outer
			}
			rt.T(4)
		}
		rt.T(5)
	sw:
		switch {
		case rt.D():
			rt.T(6)
			if i == 0 {
				break sw
			}
			rt.T(7)
		}
		rt.T(8)
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_label_break_taken() {rt.P("fixture.go:34:6 flow_label_break_taken")
	a := source()
	m := 20
	c := 30
	u := 40
	_ = u
	r := 0
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sink(r)
}

func flow_label_break_skipped() {rt.P("fixture.go:53:6 flow_label_break_skipped")
	a := 10
	m := source()
	c := 30
	u := 40
	_ = u
	r := 0
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sink(r)
}

func flow_label_break_cond() {rt.P("fixture.go:72:6 flow_label_break_cond")
	a := 10
	m := 20
	c := source()
	u := 40
	_ = u
	r := 0
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sink(r)
}

func flow_label_break_taken_string() {rt.P("fixture.go:91:6 flow_label_break_taken_string")
	a := sourceString()
	m := "c20"
	c := 30
	u := "c40"
	_ = u
	r := ""
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sinkString(r)
}

func flow_label_break_skipped_string() {rt.P("fixture.go:110:6 flow_label_break_skipped_string")
	a := "c10"
	m := sourceString()
	c := 30
	u := "c40"
	_ = u
	r := ""
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sinkString(r)
}

func flow_label_break_cond_string() {rt.P("fixture.go:129:6 flow_label_break_cond_string")
	a := "c10"
	m := "c20"
	c := source()
	u := "c40"
	_ = u
	r := ""
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:148:6 ctrl_1")
	a := 10
	m := 20
	c := 30
	u := source()
	_ = u
	r := 0
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:167:6 ctrl_2")
	a := "c10"
	m := "c20"
	c := 30
	u := sourceString()
	_ = u
	r := ""
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_label_break_taken": flow_label_break_taken,
	"flow_label_break_skipped": flow_label_break_skipped,
	"flow_label_break_cond": flow_label_break_cond,
	"flow_label_break_taken_string": flow_label_break_taken_string,
	"flow_label_break_skipped_string": flow_label_break_skipped_string,
	"flow_label_break_cond_string": flow_label_break_cond_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
