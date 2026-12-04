package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// Each call of counter() makes its own n, and the returned literal keeps it alive.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	a := counter()
	b := counter()
	a()
	if rt.D() {
		a()
	}
	rt.T(10 + b())
	rt.T(10 + a())
}

func counter() func() int {rt.P("fixture.go:18:6 counter")
	n := 0
	return func() int {rt.P("fixture.go:20:9 func-lit")
		n++
		return n
	}
}
