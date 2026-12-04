package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	var a [4]int
	// Slicing an array needs it addressable, and the slice aliases it.
	t := a[:]
	if rt.D() {
		t[2] = 5
	}
	rt.T(10 + a[2])
	rt.T(10 + len(t))
	rt.T(9)
}
