package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {defer rt.P("fixture.go:5:6 fixture")()
	rt.T(1)
	for i := 0; i < 2; i++ {
		rt.T(2)
		switch {
		case rt.D():
			rt.T(3)
			if rt.D() {
				break // ends the switch only; the loop goes on
			}
			rt.T(4)
		default:
			rt.T(5)
		}
		rt.T(6)
	}
	rt.T(9)
}
