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

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_indexfunc_predicate() {rt.P("fixture.go:28:6 flow_indexfunc_predicate")
	x := source()
	u := 20
	_ = u
	s := []int{7, x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:33:27 func-lit")
		return v < 0
	})
	sink(i)
}

func ctrl_1() {rt.P("fixture.go:39:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	s := []int{7, x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:44:27 func-lit")
		return v < 0
	})
	sink(i)
}

var flowVariants = map[string]func(){
	"flow_indexfunc_predicate": flow_indexfunc_predicate,
	"ctrl_1": ctrl_1,
}
