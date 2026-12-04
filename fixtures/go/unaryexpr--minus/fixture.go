package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The unary operator rows. The operator is - (the lexeme of the row's variant).

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
	a := 6
	if rt.D() {
		a = 7
	}
	r := -a
	rt.T(100 + r)
	rt.T(9)
}
