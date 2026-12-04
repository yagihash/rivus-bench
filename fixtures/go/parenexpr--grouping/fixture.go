package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	a, b, c := 2, 3, 4
	if rt.D() {
		a = 5
	}
	// The parentheses change what binds: (a+b)*c is 20 or 28, a+b*c is 14 or 17.
	x := (a + b) * c
	y := a + b*c
	rt.T(100 + x)
	rt.T(100 + y)
	rt.T(9)
}
