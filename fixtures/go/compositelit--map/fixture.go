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
	m := map[string]int{
		"a": val(1),
		"b": val(2),
	}
	if rt.D() {
		m["a"] = 7
	}
	rt.T(10 + m["a"])
	rt.T(10 + len(m))
	rt.T(9)
}
