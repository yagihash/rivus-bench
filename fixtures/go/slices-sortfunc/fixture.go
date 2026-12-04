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

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_sortfunc_moved() {rt.P("fixture.go:29:6 flow_sortfunc_moved")
	x := source()
	u := 20
	_ = u
	s := []int{100, x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:34:21 func-lit")
		return a - b
	})
	r := s[0]
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:41:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	s := []int{100, x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:46:21 func-lit")
		return a - b
	})
	r := s[0]
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_sortfunc_moved": flow_sortfunc_moved,
	"ctrl_1": ctrl_1,
}
