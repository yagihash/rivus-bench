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
