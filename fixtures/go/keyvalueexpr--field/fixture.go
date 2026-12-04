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

type flowPt struct{ x, y int }

func flow_field_key() {rt.P("fixture.go:38:6 flow_field_key")
	s := flowPt{y: source(), x: 20}
	r := s.y
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:44:6 ctrl_1")
	s := flowPt{y: 10, x: source()}
	r := s.y
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_field_key": flow_field_key,
	"ctrl_1": ctrl_1,
}
