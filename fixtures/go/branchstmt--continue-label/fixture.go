package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {defer rt.P("fixture.go:5:6 fixture")()
	rt.T(1)
outer:
	for i := 0; i < 2; i++ {
		rt.T(2)
		for j := 0; j < 2; j++ {
			rt.T(3)
			if rt.D() {
				continue outer
			}
			rt.T(4)
		}
		rt.T(5)
	}
	rt.T(9)
}
