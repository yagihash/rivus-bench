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

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_two_keep() {rt.P("fixture.go:21:6 flow_two_keep")
	s := []int{10, source()}
	t := s[1:]
	c := 30
	if rt.D() {
		t[0] = c
	}
	r := s[1]
	sink(r)
}

func flow_two_shared() {rt.P("fixture.go:32:6 flow_two_shared")
	s := []int{10, 20}
	t := s[1:]
	c := source()
	if rt.D() {
		t[0] = c
	}
	r := s[1]
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:43:6 ctrl_1")
	s := []int{source(), 20}
	t := s[1:]
	c := 30
	if rt.D() {
		t[0] = c
	}
	r := s[1]
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_two_keep": flow_two_keep,
	"flow_two_shared": flow_two_shared,
	"ctrl_1": ctrl_1,
}
