package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The operator rows. The operator is << (the lexeme of the row's variant); the template
// only tells the operator classes apart. The right operand is a call, so that a run shows
// whether it was evaluated and in which order.
func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
	// The operands are evaluated left to right; the result is the value of the mark.
	a := 6
	if rt.D() {
		a = 7
	}
	r := a <<
		right()
	rt.T(100 + r)
	rt.T(9)
}

// right is 2 (so that `/`, `%` and the shifts are defined) or, for && and ||, the value
// of the second decision.
func right() int {rt.P("fixture.go:23:6 right")
	rt.T(5)
	return 2
}
