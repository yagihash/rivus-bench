package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// field--box-wrap-get: for each type a flow function and its control, which differs from it in one line.

type stInt struct{ a, b int }

type slotInt[T any] struct{ n T }

func (s slotInt[T]) get() T {rt.P("fixture.go:11:21 slotInt.get")
	return s.n
}

func wrapInt[T any](s T) slotInt[T] {rt.P("fixture.go:15:6 wrapInt")
	return slotInt[T]{n: s}
}

func flow_int() {rt.P("fixture.go:19:6 flow_int")
	m := wrapInt(stInt{a: source(), b: 20})
	sink(m.get().a)
}

func ctrl_int() {rt.P("fixture.go:24:6 ctrl_int")
	m := wrapInt(stInt{a: source(), b: 20})
	sink(m.get().b)
}

type stString struct{ a, b string }

type slotString[T any] struct{ n T }

func (s slotString[T]) get() T {rt.P("fixture.go:33:24 slotString.get")
	return s.n
}

func wrapString[T any](s T) slotString[T] {rt.P("fixture.go:37:6 wrapString")
	return slotString[T]{n: s}
}

func flow_string() {rt.P("fixture.go:41:6 flow_string")
	m := wrapString(stString{a: sourceString(), b: "c20"})
	sinkString(m.get().a)
}

func ctrl_string() {rt.P("fixture.go:46:6 ctrl_string")
	m := wrapString(stString{a: sourceString(), b: "c20"})
	sinkString(m.get().b)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
