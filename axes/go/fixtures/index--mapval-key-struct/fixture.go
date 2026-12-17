package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// index--mapval-key-struct: for each type a flow function and its control, which differs from it in one line.

type itmInt struct{ a, b int }

func flow_int() {rt.P("fixture.go:9:6 flow_int")
	m := map[string]itmInt{"j": {a: source(), b: 20}, "k": {a: 30, b: 20}}
	sink(m["j"].a)
}

func ctrl_int() {rt.P("fixture.go:14:6 ctrl_int")
	m := map[string]itmInt{"j": {a: source(), b: 20}, "k": {a: 30, b: 20}}
	sink(m["k"].a)
}

type itmString struct{ a, b string }

func flow_string() {rt.P("fixture.go:21:6 flow_string")
	m := map[string]itmString{"j": {a: sourceString(), b: "c20"}, "k": {a: "c30", b: "c20"}}
	sinkString(m["j"].a)
}

func ctrl_string() {rt.P("fixture.go:26:6 ctrl_string")
	m := map[string]itmString{"j": {a: sourceString(), b: "c20"}, "k": {a: "c30", b: "c20"}}
	sinkString(m["k"].a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
