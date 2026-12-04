package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A function literal is a value: it runs when it is called, not where it is written.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	f := func(n int) int {rt.P("fixture.go:8:7 func-lit")
		rt.T(10 + n)
		return n * 2
	}
	rt.T(2)
	a := f(1)
	if rt.D() {
		a = f(a)
	}
	rt.T(20 + a)
}
