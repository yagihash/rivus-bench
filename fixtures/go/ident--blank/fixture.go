package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	// The blank identifier receives the value and the call is still made.
	_ = side()
	a, _ := pair()
	if rt.D() {
		_, a = pair()
	}
	rt.T(10 + a)
	rt.T(9)
}

func side() int {rt.P("fixture.go:17:6 side")
	rt.T(5)
	return 1
}

func pair() (int, int) {rt.P("fixture.go:22:6 pair")
	rt.T(6)
	return 2, 3
}
