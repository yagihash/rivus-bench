package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The literal's value is what the run shows: each mark is the value of a literal.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	c := 2i
	if rt.D() {
		c = 3.5i
	}
	im := imag(c)
	rt.T(int(im * 2))
	rt.T(9)
}
