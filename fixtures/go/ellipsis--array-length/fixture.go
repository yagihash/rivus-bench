package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	// [...]int takes its length from the literal: the Ellipsis stands for a count.
	a := [...]int{1, 2, 3}
	b := [...]string{2: "x"}
	if rt.D() {
		a[0] = 9
	}
	rt.T(10 + len(a))
	rt.T(10 + len(b))
	rt.T(10 + a[0])
	rt.T(9)
}
