package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

//go:generate go run ../../gen -shape=passthru -as=func -type=CellInt,CellString

// passthru--generate-func: for each unit a flow function and its control, which differs from it in one line.

type CellInt struct{ v int }

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	a, b := source(), 20
	_, _ = a, b
	sink(CellIntThru(a))
}

func ctrl_int() {rt.P("fixture.go:17:6 ctrl_int")
	a, b := source(), 20
	_, _ = a, b
	sink(CellIntThru(b))
}

type CellString struct{ v string }

func flow_string() {rt.P("fixture.go:25:6 flow_string")
	a, b := sourceString(), "c20"
	_, _ = a, b
	sinkString(CellStringThru(a))
}

func ctrl_string() {rt.P("fixture.go:31:6 ctrl_string")
	a, b := sourceString(), "c20"
	_, _ = a, b
	sinkString(CellStringThru(b))
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
