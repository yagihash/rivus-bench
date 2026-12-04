package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

type P struct {
	X, Y int
}

type L struct {
	P
	Next *L
}

func val(n int) int {rt.P("fixture.go:14:6 val")
	rt.T(5)
	return n
}

func fixture() {rt.P("fixture.go:19:6 fixture")
	rt.T(1)
	// Positional and keyed: the elements are evaluated in the order they are written;
	// the fields not named are zero.
	p := P{val(1), 2}
	q := P{
		Y: val(3),
	}
	if rt.D() {
		q.X = 4
	}
	rt.T(10 + p.X + p.Y)
	rt.T(20 + q.X + q.Y)
	rt.T(9)
}
