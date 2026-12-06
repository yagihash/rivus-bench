package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The unary operator rows. The operator is & (the lexeme of the row's variant).

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
	// The pointer aliases x: a write through it changes x.
	x := 1
	p := &x
	if rt.D() {
		*p = 2
	}
	rt.T(10 + x)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_amp_alias() {rt.P("fixture.go:21:6 flow_amp_alias")
	x := 10
	p := &x
	x = source()
	r := *p
	sink(r)
}

func flow_amp_alias_string() {rt.P("fixture.go:29:6 flow_amp_alias_string")
	x := "c10"
	p := &x
	x = sourceString()
	r := *p
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:37:6 ctrl_1")
	x := source()
	p := &x
	x = 20
	r := *p
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:45:6 ctrl_2")
	x := sourceString()
	p := &x
	x = "c20"
	r := *p
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_amp_alias": flow_amp_alias,
	"flow_amp_alias_string": flow_amp_alias_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
