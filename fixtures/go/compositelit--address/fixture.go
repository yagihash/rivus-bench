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
	// &P{...} is a pointer to a new P; the embedded field is named by its type.
	l := &L{P: P{1, 2}}
	n := &L{P{3, 4}, l}
	if rt.D() {
		n.Next.X = 9
	}
	rt.T(10 + l.X)
	rt.T(10 + n.Y)
	rt.T(9)
}
