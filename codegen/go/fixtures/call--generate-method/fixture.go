package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

//go:generate go run ../../gen -shape=call -as=method -type=CellInt,CellString

// call--generate-method: for each unit a flow function and its control, which differs from it in one line.

type CellInt struct{ v int }

func (c CellInt) on(v int) int {rt.P("fixture.go:11:18 CellInt.on")
	return v
}

func flow_int() {rt.P("fixture.go:15:6 flow_int")
	var c CellInt
	a, b := source(), 20
	_, _ = a, b
	sink(c.Call(a))
}

func ctrl_int() {rt.P("fixture.go:22:6 ctrl_int")
	var c CellInt
	a, b := source(), 20
	_, _ = a, b
	sink(c.Call(b))
}

type CellString struct{ v string }

func (c CellString) on(v string) string {rt.P("fixture.go:31:21 CellString.on")
	return v
}

func flow_string() {rt.P("fixture.go:35:6 flow_string")
	var c CellString
	a, b := sourceString(), "c20"
	_, _ = a, b
	sinkString(c.Call(a))
}

func ctrl_string() {rt.P("fixture.go:42:6 ctrl_string")
	var c CellString
	a, b := sourceString(), "c20"
	_, _ = a, b
	sinkString(c.Call(b))
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
