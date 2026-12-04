package main

import (
	"slices"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
	s := []int{3, 1, 2}
	cmp := func(a, b int) int {rt.P("fixture.go:12:9 func-lit")
		rt.T(10)
		if rt.D() {
			rt.T(11)
			return -1
		}
		rt.T(12)
		return 1
	}
	slices.SortFunc(s, cmp)
	rt.T(2)
	_ = slices.IsSortedFunc(s, cmp)
	rt.T(3)
}
