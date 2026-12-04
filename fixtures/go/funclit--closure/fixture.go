package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A closure captures the variable, not its value: the call sees the change made after the literal.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	x := 1
	show := func() {rt.P("fixture.go:9:10 func-lit")
		rt.T(10 + x)
	}
	x = 2
	if rt.D() {
		x = 3
	}
	show()
	rt.T(9)
}
