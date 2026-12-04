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
	// A slice literal shares its elements with a slice of itself.
	s := []int{
		val(1),
		val(2),
		3,
	}
	t := s[:2]
	if rt.D() {
		t[0] = 9
	}
	rt.T(10 + len(s))
	rt.T(10 + s[0])
	rt.T(9)
}
