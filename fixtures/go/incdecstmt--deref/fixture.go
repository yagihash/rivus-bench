package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// p.n++ reads and writes through the pointer; a nil pointer panics.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	var p *counter
	if rt.D() {
		p = &counter{}
	}
	p.n++
	rt.T(10 + p.n)
}

type counter struct{ n int }

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_step_deref() {rt.P("fixture.go:20:6 flow_step_deref")
	x := source()
	y := 20
	_ = y
	p := &x
	(*p)++
	sink(x)
}

func ctrl_1() {rt.P("fixture.go:29:6 ctrl_1")
	x := 10
	y := source()
	_ = y
	p := &x
	(*p)++
	sink(x)
}

var flowVariants = map[string]func(){
	"flow_step_deref": flow_step_deref,
	"ctrl_1": ctrl_1,
}
