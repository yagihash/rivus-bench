package main

import (
	"sort"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
	s := []int{3, 1, 2}
	less := func(i, j int) bool {rt.P("fixture.go:12:10 func-lit")
		rt.T(10)
		if rt.D() {
			rt.T(11)
			return true
		}
		rt.T(12)
		return false
	}
	sort.Slice(s, less)
	rt.T(2)
	sort.SliceStable(s, less)
	rt.T(3)
}
