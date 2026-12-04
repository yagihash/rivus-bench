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

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_slice_moved() {rt.P("fixture.go:29:6 flow_slice_moved")
	x := source()
	u := 20
	_ = u
	s := []int{100, x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:34:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:41:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	s := []int{100, x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:46:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_slice_moved": flow_slice_moved,
	"ctrl_1": ctrl_1,
}
