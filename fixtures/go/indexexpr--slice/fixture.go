package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	s := []int{10, 20, 30}
	i := 1
	if rt.D() {
		i = 2
	} else if rt.D() {
		// An index out of range panics: the run ends in the panic.
		i = 3
	}
	rt.T(s[i])
	rt.T(9)
}
