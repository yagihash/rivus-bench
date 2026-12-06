package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

type P struct {
	X, Y int
}

func key(n int) int {rt.P("fixture.go:9:6 key")
	rt.T(5)
	return n
}

func val(n int) int {rt.P("fixture.go:14:6 val")
	rt.T(6)
	return n
}

func fixture() {rt.P("fixture.go:19:6 fixture")
	rt.T(1)
	// The key of a struct literal is a field name, not an expression: it is not evaluated.
	p := P{
		Y: val(1),
		X: val(2),
	}
	if rt.D() {
		p.X = 3
	}
	rt.T(10 + p.X)
	rt.T(20 + p.Y)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPt_flow_field_key struct{ x, y int }

func flow_field_key() {rt.P("fixture.go:38:6 flow_field_key")
	s := flowPt_flow_field_key{y: source(), x: 20}
	r := s.y
	sink(r)
}

type flowPt_flow_field_key_string struct{ x, y string }

func flow_field_key_string() {rt.P("fixture.go:46:6 flow_field_key_string")
	s := flowPt_flow_field_key_string{y: sourceString(), x: "c20"}
	r := s.y
	sinkString(r)
}

type flowPt_ctrl_1 struct{ x, y int }

func ctrl_1() {rt.P("fixture.go:54:6 ctrl_1")
	s := flowPt_ctrl_1{y: 10, x: source()}
	r := s.y
	sink(r)
}

type flowPt_ctrl_2 struct{ x, y string }

func ctrl_2() {rt.P("fixture.go:62:6 ctrl_2")
	s := flowPt_ctrl_2{y: "c10", x: sourceString()}
	r := s.y
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_field_key": flow_field_key,
	"flow_field_key_string": flow_field_key_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
