package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	s := "hello"
	i := 1
	if rt.D() {
		i = 3
	}
	// Slicing a string gives a string; the omitted high bound is len(s).
	t := s[i:]
	rt.T(len(t))
	rt.T(9)
}
