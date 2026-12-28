package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// field--box-embed: for each type a flow function and its control, which differs from it in one line.

type stInt struct{ a, b int }

type slotInt[T any] struct{ n T }

func (s slotInt[T]) get() T {rt.P("fixture.go:11:21 slotInt.get")
	return s.n
}

type outerInt struct{ slotInt[stInt] }

func flow_int() {rt.P("fixture.go:17:6 flow_int")
	o := outerInt{slotInt[stInt]{n: stInt{a: source(), b: 20}}}
	o2 := outerInt{slotInt[stInt]{n: stInt{a: 20, b: 30}}}
	_, _ = o, o2
	sink(o.get().a)
}

func ctrl_int() {rt.P("fixture.go:24:6 ctrl_int")
	o := outerInt{slotInt[stInt]{n: stInt{a: source(), b: 20}}}
	o2 := outerInt{slotInt[stInt]{n: stInt{a: 20, b: 30}}}
	_, _ = o, o2
	sink(o2.get().a)
}

type stString struct{ a, b string }

type slotString[T any] struct{ n T }

func (s slotString[T]) get() T {rt.P("fixture.go:35:24 slotString.get")
	return s.n
}

type outerString struct{ slotString[stString] }

func flow_string() {rt.P("fixture.go:41:6 flow_string")
	o := outerString{slotString[stString]{n: stString{a: sourceString(), b: "c20"}}}
	o2 := outerString{slotString[stString]{n: stString{a: "c20", b: "c30"}}}
	_, _ = o, o2
	sinkString(o.get().a)
}

func ctrl_string() {rt.P("fixture.go:48:6 ctrl_string")
	o := outerString{slotString[stString]{n: stString{a: sourceString(), b: "c20"}}}
	o2 := outerString{slotString[stString]{n: stString{a: "c20", b: "c30"}}}
	_, _ = o, o2
	sinkString(o2.get().a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
