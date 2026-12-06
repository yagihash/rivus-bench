package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func inc(n int) int {rt.P("fixture.go:5:6 inc")
	rt.T(10)
	return n + 1
}

func dbl(n int) int {rt.P("fixture.go:10:6 dbl")
	rt.T(20)
	return n * 2
}

func apply(f func(int) int, n int) int {rt.P("fixture.go:15:6 apply")
	rt.T(30)
	return f(n)
}

// The call f(n) inside apply reaches inc or dbl: each call of apply passes a function
// chosen by a decision, so either call can reach either.
func fixture() {rt.P("fixture.go:22:6 fixture")
	rt.T(1)
	var a func(int) int = inc
	if rt.D() {
		a = dbl
	}
	x := apply(a, 1)
	rt.T(2)
	var b func(int) int = dbl
	if rt.D() {
		b = inc
	}
	y := apply(b, 2)
	_, _ = x, y
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowApply(f func(int) int, n int) int {rt.P("fixture.go:41:6 flowApply")
	return f(n)
}

func flow_param_call() {rt.P("fixture.go:45:6 flow_param_call")
	x := source()
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:49:7 func-lit")
		return n
	}
	r := flowApply(f, x)
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:56:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	f := func(n int) int {rt.P("fixture.go:60:7 func-lit")
		return n
	}
	r := flowApply(f, x)
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_param_call": flow_param_call,
	"ctrl_1": ctrl_1,
}
