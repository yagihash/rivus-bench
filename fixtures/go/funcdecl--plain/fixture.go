package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A function with a variadic parameter and named results: a bare return gives the results as they are.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	n := sum(1, 2)
	rt.T(10 + n)
	if rt.D() {
		n = sum()
		rt.T(10 + n)
	}
}

func sum(xs ...int) (total int) {rt.P("fixture.go:16:6 sum")
	for _, x := range xs {
		total += x
	}
	rt.T(2)
	return
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowPick(a, b int, rest ...int) (r int) {rt.P("fixture.go:26:6 flowPick")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func flow_param_result() {rt.P("fixture.go:35:6 flow_param_result")
	x := source()
	y := 20
	z := 30
	r := flowPick(x, y)
	if rt.D() {
		r = flowPick(x, y, z)
	}
	sink(r)
}

func flow_variadic_arg() {rt.P("fixture.go:46:6 flow_variadic_arg")
	x := 10
	y := 20
	z := source()
	r := flowPick(x, y)
	if rt.D() {
		r = flowPick(x, y, z)
	}
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:57:6 ctrl_1")
	x := 10
	y := source()
	z := 30
	r := flowPick(x, y)
	if rt.D() {
		r = flowPick(x, y, z)
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_param_result": flow_param_result,
	"flow_variadic_arg": flow_variadic_arg,
	"ctrl_1": ctrl_1,
}
