package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// field--box-set-get: for each type a flow function and its control, which differs from it in one line.

type stInt struct{ a, b int }

type slotInt[T any] struct{ n T }

func (s slotInt[T]) get() T {rt.P("fixture.go:11:21 slotInt.get")
	return s.n
}

func flow_int() {rt.P("fixture.go:15:6 flow_int")
	m := slotInt[stInt]{n: stInt{a: 20, b: 30}}
	m2 := slotInt[stInt]{n: stInt{a: 20, b: 30}}
	m.n = stInt{a: source(), b: 20}
	m2.n = stInt{a: 20, b: 30}
	sink(m.get().a)
}

func ctrl_int() {rt.P("fixture.go:23:6 ctrl_int")
	m := slotInt[stInt]{n: stInt{a: 20, b: 30}}
	m2 := slotInt[stInt]{n: stInt{a: 20, b: 30}}
	m.n = stInt{a: source(), b: 20}
	m2.n = stInt{a: 20, b: 30}
	sink(m2.get().a)
}

type stString struct{ a, b string }

type slotString[T any] struct{ n T }

func (s slotString[T]) get() T {rt.P("fixture.go:35:24 slotString.get")
	return s.n
}

func flow_string() {rt.P("fixture.go:39:6 flow_string")
	m := slotString[stString]{n: stString{a: "c20", b: "c30"}}
	m2 := slotString[stString]{n: stString{a: "c20", b: "c30"}}
	m.n = stString{a: sourceString(), b: "c20"}
	m2.n = stString{a: "c20", b: "c30"}
	sinkString(m.get().a)
}

func ctrl_string() {rt.P("fixture.go:47:6 ctrl_string")
	m := slotString[stString]{n: stString{a: "c20", b: "c30"}}
	m2 := slotString[stString]{n: stString{a: "c20", b: "c30"}}
	m.n = stString{a: sourceString(), b: "c20"}
	m2.n = stString{a: "c20", b: "c30"}
	sinkString(m2.get().a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
