package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

//go:generate go run ../../gen -shape=copy -as=func -type=CellInt,CellString

// copy--generate-func: for each unit a flow function and its control, which differs from it in one line.

type CellInt struct{ v, w int }

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	c := CellInt{v: source(), w: 20}
	d := CellIntDup(c)
	sink(d.v)
}

func ctrl_int() {rt.P("fixture.go:17:6 ctrl_int")
	c := CellInt{v: source(), w: 20}
	d := CellIntDup(c)
	sink(d.w)
}

type CellString struct{ v, w string }

func flow_string() {rt.P("fixture.go:25:6 flow_string")
	c := CellString{v: sourceString(), w: "c20"}
	d := CellStringDup(c)
	sinkString(d.v)
}

func ctrl_string() {rt.P("fixture.go:31:6 ctrl_string")
	c := CellString{v: sourceString(), w: "c20"}
	d := CellStringDup(c)
	sinkString(d.w)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
