package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A local var declaration, alone and grouped; initializers that call run in order.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	var a int = value(1)
	var (
		b    = value(2)
		c, e = pair()
	)
	var z int
	if rt.D() {
		var a = value(3)
		rt.T(10 + a)
	}
	rt.T(10 + a + b + c + e + z)
}

func value(n int) int {rt.P("fixture.go:21:6 value")
	rt.T(20 + n)
	return n
}

func pair() (int, int) {rt.P("fixture.go:26:6 pair")
	rt.T(30)
	return 4, 5
}
