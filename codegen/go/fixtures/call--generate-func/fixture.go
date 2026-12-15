package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

//go:generate go run ../../gen -shape=call -as=func -type=CellInt,CellString

// call--generate-func: for each unit a flow function and its control, which differs from it in one line.

type CellInt struct{ v int }

func onCellInt(v int) int {rt.P("fixture.go:11:6 onCellInt")
	return v
}

func flow_int() {rt.P("fixture.go:15:6 flow_int")
	a, b := source(), 20
	_, _ = a, b
	sink(CellIntCall(a))
}

func ctrl_int() {rt.P("fixture.go:21:6 ctrl_int")
	a, b := source(), 20
	_, _ = a, b
	sink(CellIntCall(b))
}

type CellString struct{ v string }

func onCellString(v string) string {rt.P("fixture.go:29:6 onCellString")
	return v
}

func flow_string() {rt.P("fixture.go:33:6 flow_string")
	a, b := sourceString(), "c20"
	_, _ = a, b
	sinkString(CellStringCall(a))
}

func ctrl_string() {rt.P("fixture.go:39:6 ctrl_string")
	a, b := sourceString(), "c20"
	_, _ = a, b
	sinkString(CellStringCall(b))
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
