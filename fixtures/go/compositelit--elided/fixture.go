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
	// The element type is left out in the inner literals: []P{{1, 2}} is []P{P{1, 2}}.
	ps := []P{
		{val(1), 2},
		{3, 4},
	}
	pp := []*P{{5, 6}}
	if rt.D() {
		pp[0].X = 7
	}
	rt.T(10 + ps[0].X)
	rt.T(10 + pp[0].X)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPt_flow_elided_field struct{ x, y int }

func flow_elided_field() {rt.P("fixture.go:39:6 flow_elided_field")
	s := []flowPt_flow_elided_field{{x: source(), y: 20}}
	r := s[0].x
	sink(r)
}

type flowPt_flow_elided_field_string struct{ x, y string }

func flow_elided_field_string() {rt.P("fixture.go:47:6 flow_elided_field_string")
	s := []flowPt_flow_elided_field_string{{x: sourceString(), y: "c20"}}
	r := s[0].x
	sinkString(r)
}

type flowPt_ctrl_1 struct{ x, y int }

func ctrl_1() {rt.P("fixture.go:55:6 ctrl_1")
	s := []flowPt_ctrl_1{{x: 10, y: source()}}
	r := s[0].x
	sink(r)
}

type flowPt_ctrl_2 struct{ x, y string }

func ctrl_2() {rt.P("fixture.go:63:6 ctrl_2")
	s := []flowPt_ctrl_2{{x: "c10", y: sourceString()}}
	r := s[0].x
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_elided_field": flow_elided_field,
	"flow_elided_field_string": flow_elided_field_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
