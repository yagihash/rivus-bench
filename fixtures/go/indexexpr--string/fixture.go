package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	s := "abc"
	i := 0
	if rt.D() {
		i = 2
	}
	// Indexing a string gives a byte.
	rt.T(int(s[i]))
	rt.T(9)
}
