package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// alloc--local: for each type a flow function and its control, which differs from it in one line.

type cellInt struct{ v int }

func flow_int() {rt.P("fixture.go:9:6 flow_int")
	a := new(cellInt)
	b := new(cellInt)
	a.v = source()
	b.v = 20
	sink(a.v)
}

func ctrl_int() {rt.P("fixture.go:17:6 ctrl_int")
	a := new(cellInt)
	b := new(cellInt)
	a.v = source()
	b.v = 20
	sink(b.v)
}

type cellString struct{ v string }

func flow_string() {rt.P("fixture.go:27:6 flow_string")
	a := new(cellString)
	b := new(cellString)
	a.v = sourceString()
	b.v = "c20"
	sinkString(a.v)
}

func ctrl_string() {rt.P("fixture.go:35:6 ctrl_string")
	a := new(cellString)
	b := new(cellString)
	a.v = sourceString()
	b.v = "c20"
	sinkString(b.v)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
