package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The unary operator rows. The operator is & (the lexeme of the row's variant).

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
	// The pointer aliases x: a write through it changes x.
	x := 1
	p := &x
	if rt.D() {
		*p = 2
	}
	rt.T(10 + x)
	rt.T(9)
}
