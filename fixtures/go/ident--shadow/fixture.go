package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	x := 1
	if rt.D() {
		x := 2
		rt.T(10 + x)
	}
	rt.T(10 + x)
	if x := shadow(); x > 0 {
		rt.T(30 + x)
	}
	rt.T(10 + x)
}

func shadow() int {rt.P("fixture.go:19:6 shadow")
	rt.T(5)
	return 3
}
