package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	xs := []int{1, 2, 3}
	n := len(xs)
	rt.T(10 + n)
	// Here the identifier len names a local function, not the builtin: the call is a call
	// of the closure.
	len := func(v []int) int {rt.P("fixture.go:12:9 func-lit")
		rt.T(5)
		return 7
	}
	if rt.D() {
		n = len(xs)
		rt.T(10 + n)
	}
	rt.T(9)
}
