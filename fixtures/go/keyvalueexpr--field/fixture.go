package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

type P struct {
	X, Y int
}

func key(n int) int {rt.P("fixture.go:9:6 key")
	rt.T(5)
	return n
}

func val(n int) int {rt.P("fixture.go:14:6 val")
	rt.T(6)
	return n
}

func fixture() {rt.P("fixture.go:19:6 fixture")
	rt.T(1)
	// The key of a struct literal is a field name, not an expression: it is not evaluated.
	p := P{
		Y: val(1),
		X: val(2),
	}
	if rt.D() {
		p.X = 3
	}
	rt.T(10 + p.X)
	rt.T(20 + p.Y)
	rt.T(9)
}
