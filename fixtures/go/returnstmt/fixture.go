package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	n, ok := pick()
	rt.T(100 + n)
	if ok {
		rt.T(2)
	}
	rt.T(9)
}

func pick() (n int, ok bool) {rt.P("fixture.go:15:6 pick")
	if rt.D() {
		return 1, true
	}
	if rt.D() {
		n = 2
		return
	}
	if rt.D() {
		return 3, false
	}
	return 4, true
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowPick(a, b int) (r int) {rt.P("fixture.go:31:6 flowPick")
	r = a
	if rt.D() {
		return b
	}
	return
}

func flow_return_named() {rt.P("fixture.go:39:6 flow_return_named")
	x := source()
	y := 20
	u := 30
	_ = u
	r := flowPick(x, y)
	sink(r)
}

func flow_return_value() {rt.P("fixture.go:48:6 flow_return_value")
	x := 10
	y := source()
	u := 30
	_ = u
	r := flowPick(x, y)
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:57:6 ctrl_1")
	x := 10
	y := 20
	u := source()
	_ = u
	r := flowPick(x, y)
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_return_named": flow_return_named,
	"flow_return_value": flow_return_value,
	"ctrl_1": ctrl_1,
}
