package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// Each iteration has its own i and v (Go 1.22); the body can change v, which the
// closure of the same iteration sees.
func fixture() {defer rt.P("fixture.go:7:6 fixture")()
	rt.T(1)
	var fs []func()
	for i, v := range []int{1, 2} {
		fs = append(fs, func() {defer rt.P("fixture.go:11:19 func-lit")()
			rt.T(10 + i + v)
		})
		if rt.D() {
			v += 5
		}
	}
	for _, f := range fs {
		f()
	}
	rt.T(9)
}
