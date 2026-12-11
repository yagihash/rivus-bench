package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// alloc--call: for each type a flow function and its control, which differs from it in one line.

type cellInt struct{ v int }

func newCellInt(v int) *cellInt {rt.P("fixture.go:9:6 newCellInt")
	return &cellInt{v: v}
}

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	a := newCellInt(source())
	b := newCellInt(20)
	_, _ = a, b
	sink(a.v)
}

func ctrl_int() {rt.P("fixture.go:20:6 ctrl_int")
	a := newCellInt(source())
	b := newCellInt(20)
	_, _ = a, b
	sink(b.v)
}

type cellString struct{ v string }

func newCellString(v string) *cellString {rt.P("fixture.go:29:6 newCellString")
	return &cellString{v: v}
}

func flow_string() {rt.P("fixture.go:33:6 flow_string")
	a := newCellString(sourceString())
	b := newCellString("c20")
	_, _ = a, b
	sinkString(a.v)
}

func ctrl_string() {rt.P("fixture.go:40:6 ctrl_string")
	a := newCellString(sourceString())
	b := newCellString("c20")
	_, _ = a, b
	sinkString(b.v)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
