package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A const spec is evaluated by the compiler: nothing runs, and a typed constant keeps its type.
const (
	small = 1
	big   = small << 3
)

func fixture() {rt.P("fixture.go:11:6 fixture")
	rt.T(1)
	if rt.D() {
		rt.T(10 + big)
	}
	rt.T(10 + small)
}
