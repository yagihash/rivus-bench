package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

//go:generate go run ../../gen -shape=dispatch -as=func -type=CellInt,CellString

// dispatch--generate-func: for each unit a flow function and its control, which differs from it in one line.

type CellInt struct{ alpha, beta int }

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	c := CellInt{alpha: source(), beta: 20}
	sink(CellIntGet(c, "alpha"))
}

func ctrl_int() {rt.P("fixture.go:16:6 ctrl_int")
	c := CellInt{alpha: source(), beta: 20}
	sink(CellIntGet(c, "beta"))
}

type CellString struct{ alpha, beta string }

func flow_string() {rt.P("fixture.go:23:6 flow_string")
	c := CellString{alpha: sourceString(), beta: "c20"}
	sinkString(CellStringGet(c, "alpha"))
}

func ctrl_string() {rt.P("fixture.go:28:6 ctrl_string")
	c := CellString{alpha: sourceString(), beta: "c20"}
	sinkString(CellStringGet(c, "beta"))
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
