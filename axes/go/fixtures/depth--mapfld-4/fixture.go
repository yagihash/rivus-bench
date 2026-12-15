package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// depth--mapfld-4: for each type a flow function and its control, which differs from it in one line.

type lv1Int struct{ a, b int }

type lv2Int struct{ x lv1Int }

type lv3Int struct{ x lv2Int }

type lv4Int struct{ x lv3Int }

func flow_int() {rt.P("fixture.go:15:6 flow_int")
	m := map[string]lv4Int{}
	e := m["k"]
	e.x.x.x.a = source()
	e.x.x.x.b = 20
	m["k"] = e
	sink(m["k"].x.x.x.a)
}

func ctrl_int() {rt.P("fixture.go:24:6 ctrl_int")
	m := map[string]lv4Int{}
	e := m["k"]
	e.x.x.x.a = source()
	e.x.x.x.b = 20
	m["k"] = e
	sink(m["k"].x.x.x.b)
}

type lv1String struct{ a, b string }

type lv2String struct{ x lv1String }

type lv3String struct{ x lv2String }

type lv4String struct{ x lv3String }

func flow_string() {rt.P("fixture.go:41:6 flow_string")
	m := map[string]lv4String{}
	e := m["k"]
	e.x.x.x.a = sourceString()
	e.x.x.x.b = "c20"
	m["k"] = e
	sinkString(m["k"].x.x.x.a)
}

func ctrl_string() {rt.P("fixture.go:50:6 ctrl_string")
	m := map[string]lv4String{}
	e := m["k"]
	e.x.x.x.a = sourceString()
	e.x.x.x.b = "c20"
	m["k"] = e
	sinkString(m["k"].x.x.x.b)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
