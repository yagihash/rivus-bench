package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The deferred call note(x) takes x when the defer statement runs (1); the closure reads
// x when the function exits (2 or 3).
func fixture() {defer rt.P("fixture.go:7:6 fixture")()
	rt.T(1)
	x := 1
	defer note(x); defer rt.S(10)
	defer func() {defer rt.P("fixture.go:11:8 func-lit")()
		rt.T(10 + x)
	}(); defer rt.S(11)
	x = 2
	if rt.D() {
		x = 3
	}
	rt.T(2)
}

func note(n int) {defer rt.P("fixture.go:21:6 note")()
	rt.T(10 + n)
}
