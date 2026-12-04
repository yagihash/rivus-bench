package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {defer rt.P("fixture.go:5:6 fixture")()
	rt.T(1)
	// Each iteration has its own i (Go 1.22). The i++ in the body changes the copy that
	// the closure of this iteration captured, so the closure sees it.
	var fs []func()
	for i := 0; i < 3; i++ {
		fs = append(fs, func() {defer rt.P("fixture.go:11:19 func-lit")()
			rt.T(10 + i)
		})
		if rt.D() {
			i++
		}
	}
	for _, f := range fs {
		f()
	}
	rt.T(9)
}
