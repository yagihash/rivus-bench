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
	// The element type is left out in the inner literals: []P{{1, 2}} is []P{P{1, 2}}.
	ps := []P{
		{val(1), 2},
		{3, 4},
	}
	pp := []*P{{5, 6}}
	if rt.D() {
		pp[0].X = 7
	}
	rt.T(10 + ps[0].X)
	rt.T(10 + pp[0].X)
	rt.T(9)
}
