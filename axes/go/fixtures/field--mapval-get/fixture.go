package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// field--mapval-get: for each type a flow function and its control, which differs from it in one line.

type mvInt struct{ a, b int }

func flow_int() {rt.P("fixture.go:9:6 flow_int")
	m := map[string]mvInt{"k": {a: source(), b: 20}}
	v := m["k"]
	sink(v.a)
}

func ctrl_int() {rt.P("fixture.go:15:6 ctrl_int")
	m := map[string]mvInt{"k": {a: source(), b: 20}}
	v := m["k"]
	sink(v.b)
}

type mvString struct{ a, b string }

func flow_string() {rt.P("fixture.go:23:6 flow_string")
	m := map[string]mvString{"k": {a: sourceString(), b: "c20"}}
	v := m["k"]
	sinkString(v.a)
}

func ctrl_string() {rt.P("fixture.go:29:6 ctrl_string")
	m := map[string]mvString{"k": {a: sourceString(), b: "c20"}}
	v := m["k"]
	sinkString(v.b)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
