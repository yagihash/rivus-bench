package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// = stores into an existing variable; a store through a pointer changes the variable it points to.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	x := 0
	x = 1
	if rt.D() {
		x = 2
	}
	rt.T(10 + x)
	p := &x
	*p = 3
	rt.T(10 + x)
}
