package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// alias--held-generic: for each type a flow function and its control, which differs from it in one line.

type objInt struct{ v int }

type twoInt[E any] struct{ first, second E }

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	a := &objInt{v: 20}
	b := &objInt{v: 30}
	h := twoInt[*objInt]{a, b}
	h.first.v = source()
	sink(a.v)
}

func ctrl_int() {rt.P("fixture.go:19:6 ctrl_int")
	a := &objInt{v: 20}
	b := &objInt{v: 30}
	h := twoInt[*objInt]{a, b}
	h.first.v = source()
	sink(b.v)
}

type objString struct{ v string }

type twoString[E any] struct{ first, second E }

func flow_string() {rt.P("fixture.go:31:6 flow_string")
	a := &objString{v: "c20"}
	b := &objString{v: "c30"}
	h := twoString[*objString]{a, b}
	h.first.v = sourceString()
	sinkString(a.v)
}

func ctrl_string() {rt.P("fixture.go:39:6 ctrl_string")
	a := &objString{v: "c20"}
	b := &objString{v: "c30"}
	h := twoString[*objString]{a, b}
	h.first.v = sourceString()
	sinkString(b.v)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
