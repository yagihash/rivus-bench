package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A block is a scope: the inner x hides the outer one until the block ends.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	x := 1
	{
		x := 2
		rt.T(10 + x)
		if rt.D() {
			x = 3
		}
		rt.T(10 + x)
	}
	rt.T(10 + x)
	{
		x++
	}
	rt.T(10 + x)
}
