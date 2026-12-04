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
	// The key of an array or slice literal is a constant index; the next element goes on from it.
	a := []int{
		2: val(1),
		val(2),
		0: 3,
	}
	if rt.D() {
		a[1] = 4
	}
	rt.T(10 + len(a))
	rt.T(10 + a[3])
	rt.T(9)
}
