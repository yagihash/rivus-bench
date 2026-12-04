package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The literal's value is what the run shows: each mark is the value of a literal.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	// An interpreted string literal: the escapes count as one byte each, a rune of
	// two bytes as two.
	s := "ab"
	if rt.D() {
		s = "a\tb\n"
	} else if rt.D() {
		s = "é"
	}
	rt.T(len(s))
	rt.T(9)
}
