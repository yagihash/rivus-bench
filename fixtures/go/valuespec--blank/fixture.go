package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A var named _ is still initialized: its initializer runs for its effect.
var _ = initBlank()

func initBlank() int {rt.P("fixture.go:8:6 initBlank")
	rt.T(1)
	return 0
}

func fixture() {rt.P("fixture.go:13:6 fixture")
	rt.T(2)
	if rt.D() {
		rt.T(3)
	}
}
