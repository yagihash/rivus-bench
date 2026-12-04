package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	x := 0
	x++
	if rt.D() {
		x++
	}
	rt.T(10 + x)
}
