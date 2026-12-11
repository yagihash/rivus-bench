package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// branch--local: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	var x int
	if true {
		x = source()
	} else {
		x = 20
	}
	sink(x)
}

func ctrl_int() {rt.P("fixture.go:17:6 ctrl_int")
	var x int
	if false {
		x = source()
	} else {
		x = 20
	}
	sink(x)
}

func flow_string() {rt.P("fixture.go:27:6 flow_string")
	var x string
	if true {
		x = sourceString()
	} else {
		x = "c20"
	}
	sinkString(x)
}

func ctrl_string() {rt.P("fixture.go:37:6 ctrl_string")
	var x string
	if false {
		x = sourceString()
	} else {
		x = "c20"
	}
	sinkString(x)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
