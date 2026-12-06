package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The right-hand sides and the index operands on the left are evaluated first, then the
// stores happen from left to right: the swap works, and xs[i] uses the old i.
func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
	a, b := 1, 2
	a, b = b, a
	rt.T(10 + a)
	xs := []int{0, 0}
	i := 0
	i, xs[i] = 1, 9
	rt.T(10 + xs[0] + xs[1])
	if rt.D() {
		i, xs[i] = 5, 7
	}
	rt.T(10 + i)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_swap() {rt.P("fixture.go:24:6 flow_swap")
	x := 10
	y := source()
	x, y = y, x
	_ = y
	sink(x)
}

func flow_swap_string() {rt.P("fixture.go:32:6 flow_swap_string")
	x := "c10"
	y := sourceString()
	x, y = y, x
	_ = y
	sinkString(x)
}

func ctrl_1() {rt.P("fixture.go:40:6 ctrl_1")
	x := source()
	y := 20
	x, y = y, x
	_ = y
	sink(x)
}

func ctrl_2() {rt.P("fixture.go:48:6 ctrl_2")
	x := sourceString()
	y := "c20"
	x, y = y, x
	_ = y
	sinkString(x)
}

var flowVariants = map[string]func(){
	"flow_swap": flow_swap,
	"flow_swap_string": flow_swap_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
