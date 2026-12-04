package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	s := []int{1, 2, 3, 4}
	// s[0:2:2] limits the capacity to 2: an append has to copy, so it does not write s[2].
	t := s[0:2:2]
	t = append(t, 9)
	if rt.D() {
		u := s[0:2]
		u = append(u, 8)
		rt.T(10 + u[2])
	}
	rt.T(10 + s[2])
	rt.T(10 + cap(t))
	rt.T(9)
}
