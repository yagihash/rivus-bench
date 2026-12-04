package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// pick answers nil or a value of one of four dynamic types from four decisions.
func pick() any {defer rt.P("fixture.go:6:6 pick")()
	if rt.D() {
		return nil
	}
	if rt.D() {
		return 1
	}
	if rt.D() {
		return "s"
	}
	if rt.D() {
		return true
	}
	return 1.5
}

func fixture() {defer rt.P("fixture.go:22:6 fixture")()
	rt.T(1)
	switch v := pick().(type) {
	case int:
		_ = v
		rt.T(2)
	case string, bool:
		_ = v
		rt.T(3)
	case nil:
		_ = v
		rt.T(4)
	default:
		_ = v
		rt.T(5)
	}
	rt.T(9)
}
