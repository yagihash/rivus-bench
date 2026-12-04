package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {defer rt.P("fixture.go:5:6 fixture")()
	rt.T(1)
	if rt.D() {
		goto skip
	}
	rt.T(2)
skip:
	rt.T(3)
	n := 0
again:
	rt.T(4)
	n++
	if n < 2 && rt.D() {
		goto again
	}
	rt.T(9)
}
