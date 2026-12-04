package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	s := []int{10, 20, 30}
	i := 1
	if rt.D() {
		i = 2
	} else if rt.D() {
		// An index out of range panics: the run ends in the panic.
		i = 3
	}
	rt.T(s[i])
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_slice_elem() {rt.P("fixture.go:21:6 flow_slice_elem")
	s := []int{source(), 7}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func flow_slice_index() {rt.P("fixture.go:33:6 flow_slice_index")
	s := []int{10, 7}
	i := source() & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:45:6 ctrl_1")
	s := []int{10, 7}
	i := 20 & 1
	u := source()
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_slice_elem": flow_slice_elem,
	"flow_slice_index": flow_slice_index,
	"ctrl_1": ctrl_1,
}
