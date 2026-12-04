package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The initializer of a package-level var is called by the package initialization, before
// main (before the driver calls fixture), and its marks come first.
var a = initA()

func initA() int {rt.P("fixture.go:9:6 initA")
	rt.T(1)
	return 1
}

func fixture() {rt.P("fixture.go:14:6 fixture")
	rt.T(2)
	if rt.D() {
		rt.T(10 + a)
	}
	rt.T(9)
}
