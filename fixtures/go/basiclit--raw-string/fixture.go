package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The literal's value is what the run shows: each mark is the value of a literal.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	// A raw string literal takes the backslash as it is: 4 bytes, not the 3 of "a\tb".
	s := "a\tb"
	if rt.D() {
		s = `a\tb`
	}
	rt.T(len(s))
	rt.T(9)
}
