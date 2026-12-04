package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {defer rt.P("fixture.go:5:6 fixture")()
	rt.T(1)
	for n := 0; ; n++ {
		rt.T(2)
		if n >= 2 || rt.D() {
			rt.T(3)
			break
		}
		rt.T(4)
	}
	rt.T(9)
}
