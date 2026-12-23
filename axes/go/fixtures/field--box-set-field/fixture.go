package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// field--box-set-field: for each type a flow function and its control, which differs from it in one line.

type stInt struct{ a, b int }

type slotInt[T any] struct{ n T }

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	m := slotInt[stInt]{n: stInt{a: 20, b: 30}}
	m.n = stInt{a: source(), b: 20}
	sink(m.n.a)
}

func ctrl_int() {rt.P("fixture.go:17:6 ctrl_int")
	m := slotInt[stInt]{n: stInt{a: 20, b: 30}}
	m.n = stInt{a: source(), b: 20}
	sink(m.n.b)
}

type stString struct{ a, b string }

type slotString[T any] struct{ n T }

func flow_string() {rt.P("fixture.go:27:6 flow_string")
	m := slotString[stString]{n: stString{a: "c20", b: "c30"}}
	m.n = stString{a: sourceString(), b: "c20"}
	sinkString(m.n.a)
}

func ctrl_string() {rt.P("fixture.go:33:6 ctrl_string")
	m := slotString[stString]{n: stString{a: "c20", b: "c30"}}
	m.n = stString{a: sourceString(), b: "c20"}
	sinkString(m.n.b)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
