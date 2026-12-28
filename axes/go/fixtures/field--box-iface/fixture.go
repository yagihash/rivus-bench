package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// field--box-iface: for each type a flow function and its control, which differs from it in one line.

type stInt struct{ a, b int }

type slotInt[T any] struct{ n T }

func (s slotInt[T]) get() T {rt.P("fixture.go:11:21 slotInt.get")
	return s.n
}

type getterInt[T any] interface{ get() T }

func flow_int() {rt.P("fixture.go:17:6 flow_int")
	var g getterInt[stInt] = slotInt[stInt]{n: stInt{a: source(), b: 20}}
	var g2 getterInt[stInt] = slotInt[stInt]{n: stInt{a: 20, b: 30}}
	_, _ = g, g2
	sink(g.get().a)
}

func ctrl_int() {rt.P("fixture.go:24:6 ctrl_int")
	var g getterInt[stInt] = slotInt[stInt]{n: stInt{a: source(), b: 20}}
	var g2 getterInt[stInt] = slotInt[stInt]{n: stInt{a: 20, b: 30}}
	_, _ = g, g2
	sink(g2.get().a)
}

type stString struct{ a, b string }

type slotString[T any] struct{ n T }

func (s slotString[T]) get() T {rt.P("fixture.go:35:24 slotString.get")
	return s.n
}

type getterString[T any] interface{ get() T }

func flow_string() {rt.P("fixture.go:41:6 flow_string")
	var g getterString[stString] = slotString[stString]{n: stString{a: sourceString(), b: "c20"}}
	var g2 getterString[stString] = slotString[stString]{n: stString{a: "c20", b: "c30"}}
	_, _ = g, g2
	sinkString(g.get().a)
}

func ctrl_string() {rt.P("fixture.go:48:6 ctrl_string")
	var g getterString[stString] = slotString[stString]{n: stString{a: sourceString(), b: "c20"}}
	var g2 getterString[stString] = slotString[stString]{n: stString{a: "c20", b: "c30"}}
	_, _ = g, g2
	sinkString(g2.get().a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
