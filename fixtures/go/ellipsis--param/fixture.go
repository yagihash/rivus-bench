package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A variadic parameter is declared with an Ellipsis: inside, xs is a slice.
func count(xs ...int) int {rt.P("fixture.go:6:6 count")
	rt.T(5)
	if xs == nil {
		return -1
	}
	return len(xs)
}

func fixture() {rt.P("fixture.go:14:6 fixture")
	rt.T(1)
	n := count()
	rt.T(100 + n)
	m := count(1, 2)
	rt.T(100 + m)
	if rt.D() {
		var none []int
		k := count(none...)
		rt.T(100 + k)
	}
	rt.T(9)
}
