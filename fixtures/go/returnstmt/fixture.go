package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {defer rt.P("fixture.go:5:6 fixture")()
	rt.T(1)
	n, ok := pick()
	rt.T(100 + n)
	if ok {
		rt.T(2)
	}
	rt.T(9)
}

func pick() (n int, ok bool) {defer rt.P("fixture.go:15:6 pick")()
	if rt.D() {
		return 1, true
	}
	if rt.D() {
		n = 2
		return
	}
	if rt.D() {
		return 3, false
	}
	return 4, true
}
