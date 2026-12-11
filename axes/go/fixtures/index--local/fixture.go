package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// index--local: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	xs := []int{source(), 20}
	sink(xs[0])
}

func ctrl_int() {rt.P("fixture.go:12:6 ctrl_int")
	xs := []int{source(), 20}
	sink(xs[1])
}

func flow_string() {rt.P("fixture.go:17:6 flow_string")
	xs := []string{sourceString(), "c20"}
	sinkString(xs[0])
}

func ctrl_string() {rt.P("fixture.go:22:6 ctrl_string")
	xs := []string{sourceString(), "c20"}
	sinkString(xs[1])
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
