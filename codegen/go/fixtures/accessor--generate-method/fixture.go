package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

//go:generate go run ../../gen -shape=accessor -as=method -type=CellInt,CellString

// accessor--generate-method: for each unit a flow function and its control, which differs from it in one line.

type CellInt struct{ v, w int }

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	c := &CellInt{v: source(), w: 20}
	sink(c.GetV())
}

func ctrl_int() {rt.P("fixture.go:16:6 ctrl_int")
	c := &CellInt{v: source(), w: 20}
	sink(c.GetW())
}

type CellString struct{ v, w string }

func flow_string() {rt.P("fixture.go:23:6 flow_string")
	c := &CellString{v: sourceString(), w: "c20"}
	sinkString(c.GetV())
}

func ctrl_string() {rt.P("fixture.go:28:6 ctrl_string")
	c := &CellString{v: sourceString(), w: "c20"}
	sinkString(c.GetW())
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
