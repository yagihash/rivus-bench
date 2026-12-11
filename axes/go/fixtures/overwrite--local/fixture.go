package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// overwrite--local: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	x, y := source(), 20
	y = 30
	sink(x)
	_ = y
}

func ctrl_int() {rt.P("fixture.go:14:6 ctrl_int")
	x, y := source(), 20
	x = 30
	sink(x)
	_ = y
}

func flow_string() {rt.P("fixture.go:21:6 flow_string")
	x, y := sourceString(), "c20"
	y = "c30"
	sinkString(x)
	_ = y
}

func ctrl_string() {rt.P("fixture.go:28:6 ctrl_string")
	x, y := sourceString(), "c20"
	x = "c30"
	sinkString(x)
	_ = y
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
