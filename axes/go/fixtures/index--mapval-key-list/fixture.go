package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// index--mapval-key-list: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	m := map[string][]int{"j": {source()}, "k": {20}}
	sink(m["j"][0])
}

func ctrl_int() {rt.P("fixture.go:12:6 ctrl_int")
	m := map[string][]int{"j": {source()}, "k": {20}}
	sink(m["k"][0])
}

func flow_string() {rt.P("fixture.go:17:6 flow_string")
	m := map[string][]string{"j": {sourceString()}, "k": {"c20"}}
	sinkString(m["j"][0])
}

func ctrl_string() {rt.P("fixture.go:22:6 ctrl_string")
	m := map[string][]string{"j": {sourceString()}, "k": {"c20"}}
	sinkString(m["k"][0])
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
