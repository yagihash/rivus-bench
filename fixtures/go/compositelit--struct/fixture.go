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

type flowPt_flow_struct_first struct{ x, y int }

func flow_struct_first() {rt.P("fixture.go:39:6 flow_struct_first")
	s := flowPt_flow_struct_first{x: source(), y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

type flowPt_flow_struct_second struct{ x, y int }

func flow_struct_second() {rt.P("fixture.go:52:6 flow_struct_second")
	s := flowPt_flow_struct_second{x: 10, y: source()}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

type flowPt_flow_struct_first_string struct{ x, y string }

func flow_struct_first_string() {rt.P("fixture.go:65:6 flow_struct_first_string")
	s := flowPt_flow_struct_first_string{x: sourceString(), y: "c20"}
	u := "c30"
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

type flowPt_flow_struct_second_string struct{ x, y string }

func flow_struct_second_string() {rt.P("fixture.go:78:6 flow_struct_second_string")
	s := flowPt_flow_struct_second_string{x: "c10", y: sourceString()}
	u := "c30"
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

type flowPt_ctrl_1 struct{ x, y int }

func ctrl_1() {rt.P("fixture.go:91:6 ctrl_1")
	s := flowPt_ctrl_1{x: 10, y: 20}
	u := source()
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

type flowPt_ctrl_2 struct{ x, y string }

func ctrl_2() {rt.P("fixture.go:104:6 ctrl_2")
	s := flowPt_ctrl_2{x: "c10", y: "c20"}
	u := sourceString()
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_struct_first": flow_struct_first,
	"flow_struct_second": flow_struct_second,
	"flow_struct_first_string": flow_struct_first_string,
	"flow_struct_second_string": flow_struct_second_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
