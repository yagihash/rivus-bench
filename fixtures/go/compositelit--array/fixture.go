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
	// [...] takes the length from the elements; an array is a value.
	a := [...]int{
		val(1),
		val(2),
		3,
	}
	b := a
	if rt.D() {
		b[0] = 9
	}
	rt.T(10 + len(a))
	rt.T(10 + a[0])
	rt.T(10 + b[0])
	rt.T(9)
}
