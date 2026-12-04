package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	s := []int{1, 2, 3, 4}
	// s[1:3] shares s's elements; a write through t shows in s.
	t := s[1:3]
	if rt.D() {
		t[0] = 9
	}
	rt.T(10 + s[1])
	rt.T(10 + len(t))
	rt.T(10 + cap(t))
	rt.T(9)
}
