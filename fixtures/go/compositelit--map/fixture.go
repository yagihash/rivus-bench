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
	m := map[string]int{
		"a": val(1),
		"b": val(2),
	}
	if rt.D() {
		m["a"] = 7
	}
	rt.T(10 + m["a"])
	rt.T(10 + len(m))
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_map_first() {rt.P("fixture.go:35:6 flow_map_first")
	m := map[int]int{0: source(), 1: 20}
	n := m
	c := 30
	u := 40
	_ = u
	if rt.D() {
		n[0] = c
	}
	r := m[0]
	if rt.D() {
		r = m[1]
	}
	sink(r)
}

func flow_map_second() {rt.P("fixture.go:51:6 flow_map_second")
	m := map[int]int{0: 10, 1: source()}
	n := m
	c := 30
	u := 40
	_ = u
	if rt.D() {
		n[0] = c
	}
	r := m[0]
	if rt.D() {
		r = m[1]
	}
	sink(r)
}

func flow_map_shared() {rt.P("fixture.go:67:6 flow_map_shared")
	m := map[int]int{0: 10, 1: 20}
	n := m
	c := source()
	u := 40
	_ = u
	if rt.D() {
		n[0] = c
	}
	r := m[0]
	if rt.D() {
		r = m[1]
	}
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:83:6 ctrl_1")
	m := map[int]int{0: 10, 1: 20}
	n := m
	c := 30
	u := source()
	_ = u
	if rt.D() {
		n[0] = c
	}
	r := m[0]
	if rt.D() {
		r = m[1]
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_map_first": flow_map_first,
	"flow_map_second": flow_map_second,
	"flow_map_shared": flow_map_shared,
	"ctrl_1": ctrl_1,
}
