package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A call that returns several values is the whole right-hand side; _ drops one.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	n, ok := pick()
	rt.T(10 + n)
	_, ok = pick()
	if ok {
		rt.T(2)
	}
	rt.T(9)
}

func pick() (int, bool) {rt.P("fixture.go:17:6 pick")
	if rt.D() {
		return 1, true
	}
	return 2, false
}
