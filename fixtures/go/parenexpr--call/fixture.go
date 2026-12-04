package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	f := one
	if rt.D() {
		f = two
	}
	// The callee is a parenthesized expression: (f)(1) is the call of the function f holds.
	n := (f)(1)
	rt.T(10 + n)
	m := (one)(1)
	rt.T(10 + m)
	rt.T(9)
}

func one(n int) int {rt.P("fixture.go:19:6 one")
	rt.T(5)
	return n
}

func two(n int) int {rt.P("fixture.go:24:6 two")
	rt.T(6)
	return n + 1
}
