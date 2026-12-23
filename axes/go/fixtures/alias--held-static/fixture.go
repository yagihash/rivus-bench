package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// alias--held-static: for each type a flow function and its control, which differs from it in one line.

type objInt struct{ v int }

var oneInt, twoInt *objInt

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	a := &objInt{v: 20}
	b := &objInt{v: 30}
	oneInt = a
	twoInt = b
	oneInt.v = source()
	sink(a.v)
}

func ctrl_int() {rt.P("fixture.go:20:6 ctrl_int")
	a := &objInt{v: 20}
	b := &objInt{v: 30}
	oneInt = a
	twoInt = b
	oneInt.v = source()
	sink(b.v)
}

type objString struct{ v string }

var oneString, twoString *objString

func flow_string() {rt.P("fixture.go:33:6 flow_string")
	a := &objString{v: "c20"}
	b := &objString{v: "c30"}
	oneString = a
	twoString = b
	oneString.v = sourceString()
	sinkString(a.v)
}

func ctrl_string() {rt.P("fixture.go:42:6 ctrl_string")
	a := &objString{v: "c20"}
	b := &objString{v: "c30"}
	oneString = a
	twoString = b
	oneString.v = sourceString()
	sinkString(b.v)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
