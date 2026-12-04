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

// f holds one of two functions, chosen by a decision; the call f(1) reaches that one.
func fixture() {rt.P("fixture.go:16:6 fixture")
	rt.T(1)
	var f func(int) int
	if rt.D() {
		f = inc
	} else {
		f = dbl
	}
	rt.T(2)
	n := f(1)
	_ = n
	rt.T(9)
}
