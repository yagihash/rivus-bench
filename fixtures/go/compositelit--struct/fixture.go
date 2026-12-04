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
	// Positional and keyed: the elements are evaluated in the order they are written;
	// the fields not named are zero.
	p := P{val(1), 2}
	q := P{
		Y: val(3),
	}
	if rt.D() {
		q.X = 4
	}
	rt.T(10 + p.X + p.Y)
	rt.T(20 + q.X + q.Y)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPt struct{ x, y int }

func flow_struct_first() {rt.P("fixture.go:39:6 flow_struct_first")
	s := flowPt{x: source(), y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func flow_struct_second() {rt.P("fixture.go:50:6 flow_struct_second")
	s := flowPt{x: 10, y: source()}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:61:6 ctrl_1")
	s := flowPt{x: 10, y: 20}
	u := source()
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_struct_first": flow_struct_first,
	"flow_struct_second": flow_struct_second,
	"ctrl_1": ctrl_1,
}
