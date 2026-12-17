package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// field--mapval-write: for each type a flow function and its control, which differs from it in one line.

type mvInt struct{ a, b int }

func flow_int() {rt.P("fixture.go:9:6 flow_int")
	m := map[string]*mvInt{"k": {a: 30, b: 20}}
	m["k"].a = source()
	sink(m["k"].a)
}

func ctrl_int() {rt.P("fixture.go:15:6 ctrl_int")
	m := map[string]*mvInt{"k": {a: 30, b: 20}}
	m["k"].a = source()
	sink(m["k"].b)
}

type mvString struct{ a, b string }

func flow_string() {rt.P("fixture.go:23:6 flow_string")
	m := map[string]*mvString{"k": {a: "c30", b: "c20"}}
	m["k"].a = sourceString()
	sinkString(m["k"].a)
}

func ctrl_string() {rt.P("fixture.go:29:6 ctrl_string")
	m := map[string]*mvString{"k": {a: "c30", b: "c20"}}
	m["k"].a = sourceString()
	sinkString(m["k"].b)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
