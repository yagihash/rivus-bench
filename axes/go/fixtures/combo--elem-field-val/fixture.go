package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// combo--elem-field-val: for each type a flow function and its control, which differs from it in one line.

type kvInt struct{ k, v int }

func flow_int() {rt.P("fixture.go:9:6 flow_int")
	xs := []kvInt{{20, source()}}
	sink(xs[0].v)
}

func ctrl_int() {rt.P("fixture.go:14:6 ctrl_int")
	xs := []kvInt{{20, source()}}
	sink(xs[0].k)
}

type kvString struct{ k, v string }

func flow_string() {rt.P("fixture.go:21:6 flow_string")
	xs := []kvString{{"c20", sourceString()}}
	sinkString(xs[0].v)
}

func ctrl_string() {rt.P("fixture.go:26:6 ctrl_string")
	xs := []kvString{{"c20", sourceString()}}
	sinkString(xs[0].k)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
