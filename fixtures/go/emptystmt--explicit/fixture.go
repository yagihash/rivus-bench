package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The statement ; does nothing, also as the whole body of a loop.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	;
	for i := 0; i < 2 && rt.D(); i++ {
		;
	}
	rt.T(9)
}
