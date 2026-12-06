package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	switch {
	case rt.D():
		rt.T(2)
		fallthrough
	case rt.D():
		rt.T(3)
	default:
		rt.T(4)
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_fallthrough_first() {rt.P("fixture.go:21:6 flow_fallthrough_first")
	a := source()
	b := 20
	c := 30
	u := 40
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = a
		fallthrough
	case false:
		r += b
	}
	sink(r)
}

func flow_fallthrough_next() {rt.P("fixture.go:38:6 flow_fallthrough_next")
	a := 10
	b := source()
	c := 30
	u := 40
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = a
		fallthrough
	case false:
		r += b
	}
	sink(r)
}

func flow_fallthrough_cond() {rt.P("fixture.go:55:6 flow_fallthrough_cond")
	a := 10
	b := 20
	c := source()
	u := 40
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = a
		fallthrough
	case false:
		r += b
	}
	sink(r)
}

func flow_fallthrough_first_string() {rt.P("fixture.go:72:6 flow_fallthrough_first_string")
	a := sourceString()
	b := "c20"
	c := 30
	u := "c40"
	_ = u
	r := ""
	switch {
	case c >= 0 && rt.D():
		r = a
		fallthrough
	case false:
		r += b
	}
	sinkString(r)
}

func flow_fallthrough_next_string() {rt.P("fixture.go:89:6 flow_fallthrough_next_string")
	a := "c10"
	b := sourceString()
	c := 30
	u := "c40"
	_ = u
	r := ""
	switch {
	case c >= 0 && rt.D():
		r = a
		fallthrough
	case false:
		r += b
	}
	sinkString(r)
}

func flow_fallthrough_cond_string() {rt.P("fixture.go:106:6 flow_fallthrough_cond_string")
	a := "c10"
	b := "c20"
	c := source()
	u := "c40"
	_ = u
	r := ""
	switch {
	case c >= 0 && rt.D():
		r = a
		fallthrough
	case false:
		r += b
	}
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:123:6 ctrl_1")
	a := 10
	b := 20
	c := 30
	u := source()
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = a
		fallthrough
	case false:
		r += b
	}
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:140:6 ctrl_2")
	a := "c10"
	b := "c20"
	c := 30
	u := sourceString()
	_ = u
	r := ""
	switch {
	case c >= 0 && rt.D():
		r = a
		fallthrough
	case false:
		r += b
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_fallthrough_first": flow_fallthrough_first,
	"flow_fallthrough_next": flow_fallthrough_next,
	"flow_fallthrough_cond": flow_fallthrough_cond,
	"flow_fallthrough_first_string": flow_fallthrough_first_string,
	"flow_fallthrough_next_string": flow_fallthrough_next_string,
	"flow_fallthrough_cond_string": flow_fallthrough_cond_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
