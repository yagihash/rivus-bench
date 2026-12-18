package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// overwrite--noref-cond: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	x := source()
	k := 0
	if k > 0 {
		x = 30
	}
	sink(x)
}

func ctrl_int() {rt.P("fixture.go:16:6 ctrl_int")
	x := source()
	k := 1
	if k > 0 {
		x = 30
	}
	sink(x)
}

func flow_string() {rt.P("fixture.go:25:6 flow_string")
	x := sourceString()
	k := 0
	if k > 0 {
		x = "c30"
	}
	sinkString(x)
}

func ctrl_string() {rt.P("fixture.go:34:6 ctrl_string")
	x := sourceString()
	k := 1
	if k > 0 {
		x = "c30"
	}
	sinkString(x)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
