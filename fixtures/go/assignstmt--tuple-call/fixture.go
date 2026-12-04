package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A call that returns several values is the whole right-hand side; _ drops one.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	n, ok := pick()
	rt.T(10 + n)
	_, ok = pick()
	if ok {
		rt.T(2)
	}
	rt.T(9)
}

func pick() (int, bool) {rt.P("fixture.go:17:6 pick")
	if rt.D() {
		return 1, true
	}
	return 2, false
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowPair(p, q int) (int, int) {rt.P("fixture.go:26:6 flowPair")
	return q, p
}

func flow_tuple_second() {rt.P("fixture.go:30:6 flow_tuple_second")
	p := 10
	q := source()
	u := 30
	_ = u
	a, b := flowPair(p, q)
	_ = b
	sink(a)
}

func ctrl_1() {rt.P("fixture.go:40:6 ctrl_1")
	p := source()
	q := 20
	u := 30
	_ = u
	a, b := flowPair(p, q)
	_ = b
	sink(a)
}

var flowVariants = map[string]func(){
	"flow_tuple_second": flow_tuple_second,
	"ctrl_1": ctrl_1,
}
