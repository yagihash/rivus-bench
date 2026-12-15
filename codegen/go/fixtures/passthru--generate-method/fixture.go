package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

//go:generate go run ../../gen -shape=passthru -as=method -type=CellInt,CellString

// passthru--generate-method: for each unit a flow function and its control, which differs from it in one line.

type CellInt struct{ v int }

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	var c CellInt
	a, b := source(), 20
	_, _ = a, b
	sink(c.Thru(a))
}

func ctrl_int() {rt.P("fixture.go:18:6 ctrl_int")
	var c CellInt
	a, b := source(), 20
	_, _ = a, b
	sink(c.Thru(b))
}

type CellString struct{ v string }

func flow_string() {rt.P("fixture.go:27:6 flow_string")
	var c CellString
	a, b := sourceString(), "c20"
	_, _ = a, b
	sinkString(c.Thru(a))
}

func ctrl_string() {rt.P("fixture.go:34:6 ctrl_string")
	var c CellString
	a, b := sourceString(), "c20"
	_, _ = a, b
	sinkString(c.Thru(b))
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
