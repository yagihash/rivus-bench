package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

type P struct {
	X, Y int
}

type L struct {
	P
	Next *L
}

func val(n int) int {rt.P("fixture.go:14:6 val")
	rt.T(5)
	return n
}

func fixture() {rt.P("fixture.go:19:6 fixture")
	rt.T(1)
	// A slice literal shares its elements with a slice of itself.
	s := []int{
		val(1),
		val(2),
		3,
	}
	t := s[:2]
	if rt.D() {
		t[0] = 9
	}
	rt.T(10 + len(s))
	rt.T(10 + s[0])
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_slice_first() {rt.P("fixture.go:38:6 flow_slice_first")
	s := []int{source(), 20}
	t := s
	c := 30
	u := 40
	_ = u
	if rt.D() {
		t[0] = c
	}
	r := s[0]
	if rt.D() {
		r = s[1]
	}
	sink(r)
}

func flow_slice_second() {rt.P("fixture.go:54:6 flow_slice_second")
	s := []int{10, source()}
	t := s
	c := 30
	u := 40
	_ = u
	if rt.D() {
		t[0] = c
	}
	r := s[0]
	if rt.D() {
		r = s[1]
	}
	sink(r)
}

func flow_slice_shared() {rt.P("fixture.go:70:6 flow_slice_shared")
	s := []int{10, 20}
	t := s
	c := source()
	u := 40
	_ = u
	if rt.D() {
		t[0] = c
	}
	r := s[0]
	if rt.D() {
		r = s[1]
	}
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:86:6 ctrl_1")
	s := []int{10, 20}
	t := s
	c := 30
	u := source()
	_ = u
	if rt.D() {
		t[0] = c
	}
	r := s[0]
	if rt.D() {
		r = s[1]
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_slice_first": flow_slice_first,
	"flow_slice_second": flow_slice_second,
	"flow_slice_shared": flow_slice_shared,
	"ctrl_1": ctrl_1,
}
