package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// cond marks the evaluation of a case expression, then decides it.
func cond(n int) bool {defer rt.P("fixture.go:6:6 cond")()
	rt.T(n)
	return rt.D()
}

func fixture() {defer rt.P("fixture.go:11:6 fixture")()
	rt.T(1)
	switch {
	case cond(10):
		rt.T(2)
		fallthrough
	case cond(11):
		rt.T(3)
	case cond(12):
		rt.T(4)
	default:
		rt.T(5)
	}
	rt.T(9)
}
