package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// cond marks the evaluation of a case expression, then decides it.
func cond(n int) bool {rt.P("fixture.go:6:6 cond")
	rt.T(n)
	return rt.D()
}

func fixture() {rt.P("fixture.go:11:6 fixture")
	rt.T(1)
	switch {
	case cond(10):
		rt.T(2)
		fallthrough
	case cond(11):
		rt.T(3)
	case cond(12):
		rt.T(4)
	default:
		rt.T(5)
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_tagless_first() {rt.P("fixture.go:29:6 flow_tagless_first")
	c := 40
	u := 50
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = source()
	case rt.D():
		r = 20
	default:
		r = 30
	}
	sink(r)
}

func flow_tagless_second() {rt.P("fixture.go:45:6 flow_tagless_second")
	c := 40
	u := 50
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = 10
	case rt.D():
		r = source()
	default:
		r = 30
	}
	sink(r)
}

func flow_tagless_default() {rt.P("fixture.go:61:6 flow_tagless_default")
	c := 40
	u := 50
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = 10
	case rt.D():
		r = 20
	default:
		r = source()
	}
	sink(r)
}

func flow_tagless_cond() {rt.P("fixture.go:77:6 flow_tagless_cond")
	c := source()
	u := 50
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = 10
	case rt.D():
		r = 20
	default:
		r = 30
	}
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:93:6 ctrl_1")
	c := 40
	u := source()
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = 10
	case rt.D():
		r = 20
	default:
		r = 30
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_tagless_first": flow_tagless_first,
	"flow_tagless_second": flow_tagless_second,
	"flow_tagless_default": flow_tagless_default,
	"flow_tagless_cond": flow_tagless_cond,
	"ctrl_1": ctrl_1,
}
