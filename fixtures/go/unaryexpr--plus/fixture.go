package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The unary operator rows. The operator is + (the lexeme of the row's variant).

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
	a := 6
	if rt.D() {
		a = 7
	}
	r := +a
	rt.T(100 + r)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_operand() {rt.P("fixture.go:20:6 flow_operand")
	x := source()
	u := 20
	_ = u
	r := +x
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:28:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	r := +x
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_operand": flow_operand,
	"ctrl_1": ctrl_1,
}
