package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {defer rt.P("fixture.go:5:6 fixture")()
	rt.T(1)
	if rt.D() {
		rt.T(2)
	}
	rt.T(9)
}
