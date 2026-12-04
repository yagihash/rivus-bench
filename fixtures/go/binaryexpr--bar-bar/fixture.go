package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The operator rows. The operator is || (the lexeme of the row's variant); the template
// only tells the operator classes apart. The right operand is a call, so that a run shows
// whether it was evaluated and in which order.
func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
	// Short-circuit: the right operand runs only if the left one does not decide the result.
	if rt.D() || right() {
		rt.T(2)
	} else {
		rt.T(3)
	}
	rt.T(9)
}

// right is 2 (so that `/`, `%` and the shifts are defined) or, for && and ||, the value
// of the second decision.
func right() bool {rt.P("fixture.go:21:6 right")
	rt.T(5)
	return rt.D()
}
