package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The operator rows. The operator is >= (the lexeme of the row's variant); the template
// only tells the operator classes apart. The right operand is a call, so that a run shows
// whether it was evaluated and in which order.
func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
	// The left operand is 1, 2 or 3 and the right one 2: both outcomes of every comparison.
	a := 2
	if rt.D() {
		a = 1
	} else if rt.D() {
		a = 3
	}
	if a >= right() {
		rt.T(2)
	} else {
		rt.T(3)
	}
	rt.T(9)
}

// right is 2 (so that `/`, `%` and the shifts are defined) or, for && and ||, the value
// of the second decision.
func right() int {rt.P("fixture.go:27:6 right")
	rt.T(5)
	return 2
}
