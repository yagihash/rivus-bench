package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// pick answers 1, 2, 3 or 4 from three decisions.
func pick() int {defer rt.P("fixture.go:6:6 pick")()
	if rt.D() {
		return 1
	}
	if rt.D() {
		return 2
	}
	if rt.D() {
		return 3
	}
	return 4
}

func fixture() {defer rt.P("fixture.go:19:6 fixture")()
	rt.T(1)
	switch v := pick(); v {
	case 1:
		rt.T(2)
		fallthrough
	case 2, 3:
		rt.T(3)
	default:
		rt.T(4)
	}
	rt.T(9)
}
