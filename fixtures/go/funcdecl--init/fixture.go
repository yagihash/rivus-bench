package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The runtime calls every func init() once, in the order of the source, before main: their
// marks come before the fixture's, and nothing in the source calls them.
func init() {rt.P("fixture.go:7:6 init")
	rt.T(1)
}

func init() {rt.P("fixture.go:11:6 init")
	rt.T(2)
}

func fixture() {rt.P("fixture.go:15:6 fixture")
	rt.T(3)
	if rt.D() {
		rt.T(4)
	}
}
