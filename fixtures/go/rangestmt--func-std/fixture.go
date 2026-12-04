package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"
import "slices"

// The iterator is the standard library's: it calls the body from std, so the body's
// call has via "std".
func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
	for v := range slices.Values([]int{1, 2}) {rt.PB("fixture.go:10:2 range-body")
		rt.T(10 + v)
		if rt.D() {
			rt.T(3)
			break
		}
		rt.T(4)
	}
	rt.T(9)
}
