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

// The call f(n) inside apply reaches inc from the first call of apply and dbl from the
// second. Each call of apply passes a function chosen by a decision.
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
