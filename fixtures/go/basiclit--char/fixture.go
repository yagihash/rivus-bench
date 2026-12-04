package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The literal's value is what the run shows: each mark is the value of a literal.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	// A rune literal is an untyped integer constant: the code point.
	r := 'a'
	if rt.D() {
		r = '\n'
	} else if rt.D() {
		r = 'é'
	}
	rt.T(int(r))
	rt.T(9)
}
