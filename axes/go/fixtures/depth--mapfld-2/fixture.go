package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// depth--mapfld-2: for each type a flow function and its control, which differs from it in one line.

type lv1Int struct{ a, b int }

type lv2Int struct{ x lv1Int }

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	m := map[string]lv2Int{}
	e := m["k"]
	e.x.a = source()
	e.x.b = 20
	m["k"] = e
	sink(m["k"].x.a)
}

func ctrl_int() {rt.P("fixture.go:20:6 ctrl_int")
	m := map[string]lv2Int{}
	e := m["k"]
	e.x.a = source()
	e.x.b = 20
	m["k"] = e
	sink(m["k"].x.b)
}

type lv1String struct{ a, b string }

type lv2String struct{ x lv1String }

func flow_string() {rt.P("fixture.go:33:6 flow_string")
	m := map[string]lv2String{}
	e := m["k"]
	e.x.a = sourceString()
	e.x.b = "c20"
	m["k"] = e
	sinkString(m["k"].x.a)
}

func ctrl_string() {rt.P("fixture.go:42:6 ctrl_string")
	m := map[string]lv2String{}
	e := m["k"]
	e.x.a = sourceString()
	e.x.b = "c20"
	m["k"] = e
	sinkString(m["k"].x.b)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
