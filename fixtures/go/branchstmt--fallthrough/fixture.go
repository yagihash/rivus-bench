package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {defer rt.P("fixture.go:5:6 fixture")()
	rt.T(1)
	switch {
	case rt.D():
		rt.T(2)
		fallthrough
	case rt.D():
		rt.T(3)
	default:
		rt.T(4)
	}
	rt.T(9)
}
