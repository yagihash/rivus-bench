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
				continue outer
			}
			rt.T(4)
		}
		rt.T(5)
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_label_continue_not_taken() {rt.P("fixture.go:24:6 flow_label_continue_not_taken")
	a := source()
	c := 30
	u := 40
	_ = u
	out := 20
	outer:
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0 && rt.D():
			continue outer
		}
		out = a
	}
	sink(out)
}

func flow_label_continue_always() {rt.P("fixture.go:41:6 flow_label_continue_always")
	a := 10
	c := 30
	u := 40
	_ = u
	out := source()
	outer:
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0 && rt.D():
			continue outer
		}
		out = a
	}
	sink(out)
}

func flow_label_continue_cond() {rt.P("fixture.go:58:6 flow_label_continue_cond")
	a := 10
	c := source()
	u := 40
	_ = u
	out := 20
	outer:
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0 && rt.D():
			continue outer
		}
		out = a
	}
	sink(out)
}

func ctrl_1() {rt.P("fixture.go:75:6 ctrl_1")
	a := 10
	c := 30
	u := source()
	_ = u
	out := 20
	outer:
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0 && rt.D():
			continue outer
		}
		out = a
	}
	sink(out)
}

var flowVariants = map[string]func(){
	"flow_label_continue_not_taken": flow_label_continue_not_taken,
	"flow_label_continue_always": flow_label_continue_always,
	"flow_label_continue_cond": flow_label_continue_cond,
	"ctrl_1": ctrl_1,
}
