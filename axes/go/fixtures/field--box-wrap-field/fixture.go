package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// field--box-wrap-field: for each type a flow function and its control, which differs from it in one line.

type stInt struct{ a, b int }

type slotInt[T any] struct{ n T }

func wrapInt[T any](s T) slotInt[T] {rt.P("fixture.go:11:6 wrapInt")
	return slotInt[T]{n: s}
}

func flow_int() {rt.P("fixture.go:15:6 flow_int")
	m := wrapInt(stInt{a: source(), b: 20})
	m2 := wrapInt(stInt{a: 20, b: 30})
	_, _ = m, m2
	sink(m.n.a)
}

func ctrl_int() {rt.P("fixture.go:22:6 ctrl_int")
	m := wrapInt(stInt{a: source(), b: 20})
	m2 := wrapInt(stInt{a: 20, b: 30})
	_, _ = m, m2
	sink(m2.n.a)
}

type stString struct{ a, b string }

type slotString[T any] struct{ n T }

func wrapString[T any](s T) slotString[T] {rt.P("fixture.go:33:6 wrapString")
	return slotString[T]{n: s}
}

func flow_string() {rt.P("fixture.go:37:6 flow_string")
	m := wrapString(stString{a: sourceString(), b: "c20"})
	m2 := wrapString(stString{a: "c20", b: "c30"})
	_, _ = m, m2
	sinkString(m.n.a)
}

func ctrl_string() {rt.P("fixture.go:44:6 ctrl_string")
	m := wrapString(stString{a: sourceString(), b: "c20"})
	m2 := wrapString(stString{a: "c20", b: "c30"})
	_, _ = m, m2
	sinkString(m2.n.a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
