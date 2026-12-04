package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The unary operator rows. The operator is ! (the lexeme of the row's variant).

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
	a := rt.D()
	if !a {
		rt.T(2)
	} else {
		rt.T(3)
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_bang_cond() {rt.P("fixture.go:20:6 flow_bang_cond")
	x := source()
	u := 20
	_ = u
	ok := x > 0
	r := 0
	if !ok {
		r = 1
	}
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:32:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	ok := x > 0
	r := 0
	if !ok {
		r = 1
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_bang_cond": flow_bang_cond,
	"ctrl_1": ctrl_1,
}
