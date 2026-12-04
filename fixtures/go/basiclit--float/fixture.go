package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The literal's value is what the run shows: each mark is the value of a literal.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	f := 1.5
	if rt.D() {
		f = .25e1
	}
	g := f * 10
	rt.T(int(g))
	rt.T(9)
}
