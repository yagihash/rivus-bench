package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	for n := 0; n < 2 && rt.D(); n++ {
		rt.T(2)
		if rt.D() {
			rt.T(3)
			continue
		}
		rt.T(4)
		if rt.D() {
			rt.T(5)
			break
		}
		rt.T(6)
	}
	rt.T(9)
}
