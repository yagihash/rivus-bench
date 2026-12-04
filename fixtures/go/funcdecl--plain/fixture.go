package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A function with a variadic parameter and named results: a bare return gives the results as they are.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	n := sum(1, 2)
	rt.T(10 + n)
	if rt.D() {
		n = sum()
		rt.T(10 + n)
	}
}

func sum(xs ...int) (total int) {rt.P("fixture.go:16:6 sum")
	for _, x := range xs {
		total += x
	}
	rt.T(2)
	return
}
