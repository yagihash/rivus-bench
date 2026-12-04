package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// One var declaration with several specs: each initializer runs once, in dependency order
// (second reads first), and the spec without a call runs nothing.
var (
	first  = initFirst()
	second = initSecond(first)
	third  = 3
)

func initFirst() int {rt.P("fixture.go:13:6 initFirst")
	rt.T(1)
	return 1
}

func initSecond(n int) int {rt.P("fixture.go:18:6 initSecond")
	rt.T(2)
	return n + 1
}

func fixture() {rt.P("fixture.go:23:6 fixture")
	rt.T(3)
	if rt.D() {
		rt.T(10 + second + third)
	}
	rt.T(9)
}
