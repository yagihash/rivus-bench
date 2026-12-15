package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// depth--mapfld-1: for each type a flow function and its control, which differs from it in one line.

type lv1Int struct{ a, b int }

func flow_int() {rt.P("fixture.go:9:6 flow_int")
	m := map[string]lv1Int{}
	e := m["k"]
	e.a = source()
	e.b = 20
	m["k"] = e
	sink(m["k"].a)
}

func ctrl_int() {rt.P("fixture.go:18:6 ctrl_int")
	m := map[string]lv1Int{}
	e := m["k"]
	e.a = source()
	e.b = 20
	m["k"] = e
	sink(m["k"].b)
}

type lv1String struct{ a, b string }

func flow_string() {rt.P("fixture.go:29:6 flow_string")
	m := map[string]lv1String{}
	e := m["k"]
	e.a = sourceString()
	e.b = "c20"
	m["k"] = e
	sinkString(m["k"].a)
}

func ctrl_string() {rt.P("fixture.go:38:6 ctrl_string")
	m := map[string]lv1String{}
	e := m["k"]
	e.a = sourceString()
	e.b = "c20"
	m["k"] = e
	sinkString(m["k"].b)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
