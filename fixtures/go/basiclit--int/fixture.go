package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The literal's value is what the run shows: each mark is the value of a literal.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	// Decimal, hexadecimal, octal, binary and a digit separator: 10, 16, 8, 2, 1000.
	n := 10
	if rt.D() {
		n = 0x10
	} else if rt.D() {
		n = 0o10
	} else if rt.D() {
		n = 0b10
	}
	rt.T(n)
	rt.T(1_000)
	rt.T(9)
}
