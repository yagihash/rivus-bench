package main

import (
	"sort"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
	s := []int{1, 2, 3, 4}
	ge := func(i int) bool {rt.P("fixture.go:12:8 func-lit")
		rt.T(10)
		if rt.D() {
			rt.T(11)
			return true
		}
		rt.T(12)
		return false
	}
	n := len(s)
	i := sort.Search(n, ge)
	rt.T(2)
	_ = i
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_search_predicate() {rt.P("fixture.go:29:6 flow_search_predicate")
	x := source()
	u := 20
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:34:22 func-lit")
		return j >= k
	})
	sink(i)
}

func ctrl_1() {rt.P("fixture.go:40:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:45:22 func-lit")
		return j >= k
	})
	sink(i)
}

var flowVariants = map[string]func(){
	"flow_search_predicate": flow_search_predicate,
	"ctrl_1": ctrl_1,
}
