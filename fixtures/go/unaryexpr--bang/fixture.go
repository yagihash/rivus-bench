package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The unary operator rows. The operator is ! (the lexeme of the row's variant).

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
	a := rt.D()
	if !a {
		rt.T(2)
	} else {
		rt.T(3)
	}
	rt.T(9)
}
