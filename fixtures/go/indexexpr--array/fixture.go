package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	a := [3]int{10, 20, 30}
	i := 1
	if rt.D() {
		i = 2
	}
	// The index is a variable, the element is a copy; writing it changes the array only.
	b := a[i]
	a[i] = 0
	rt.T(b)
	rt.T(a[i])
	rt.T(9)
}
