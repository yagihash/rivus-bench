package main

import (
	"slices"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
	s := []int{1, 2, 3}
	pred := func(v int) bool {rt.P("fixture.go:12:10 func-lit")
		rt.T(10)
		if rt.D() {
			rt.T(11)
			return true
		}
		rt.T(12)
		return false
	}
	i := slices.IndexFunc(s, pred)
	rt.T(2)
	_ = i
}
