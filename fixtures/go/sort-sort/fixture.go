package main

import (
	"sort"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type S []int

func (s S) Len() int {rt.P("fixture.go:11:12 S.Len")
	rt.T(10)
	return len(s)
}

func (s S) Less(i, j int) bool {rt.P("fixture.go:16:12 S.Less")
	rt.T(11)
	if rt.D() {
		rt.T(12)
		return true
	}
	rt.T(13)
	return false
}

func (s S) Swap(i, j int) {rt.P("fixture.go:26:12 S.Swap")
	rt.T(14)
	s[i], s[j] = s[j], s[i]
}

func fixture() {rt.P("fixture.go:31:6 fixture")
	rt.T(1)
	s := S{3, 1, 2}
	sort.Sort(s)
	rt.T(2)
	sort.Stable(s)
	rt.T(3)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowBy []int

func (s flowBy) Len() int {rt.P("fixture.go:44:17 flowBy.Len")
	return len(s)
}

func (s flowBy) Less(i, j int) bool {rt.P("fixture.go:48:17 flowBy.Less")
	return s[i] < s[j]
}

func (s flowBy) Swap(i, j int) {rt.P("fixture.go:52:17 flowBy.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved() {rt.P("fixture.go:56:6 flow_sort_moved")
	x := source()
	u := 20
	_ = u
	s := []int{100, x}
	b := flowBy(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:67:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	s := []int{100, x}
	b := flowBy(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_sort_moved": flow_sort_moved,
	"ctrl_1": ctrl_1,
}
