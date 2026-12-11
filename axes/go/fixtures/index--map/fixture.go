package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// index--map: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	m := map[string]int{"a": source(), "b": 20}
	sink(m["a"])
}

func ctrl_int() {rt.P("fixture.go:12:6 ctrl_int")
	m := map[string]int{"a": source(), "b": 20}
	sink(m["b"])
}

func flow_string() {rt.P("fixture.go:17:6 flow_string")
	m := map[string]string{"a": sourceString(), "b": "c20"}
	sinkString(m["a"])
}

func ctrl_string() {rt.P("fixture.go:22:6 ctrl_string")
	m := map[string]string{"a": sourceString(), "b": "c20"}
	sinkString(m["b"])
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
