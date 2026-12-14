package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// depth--fld-2: for each type a flow function and its control, which differs from it in one line.

type lv1Int struct{ a, b int }

type lv2Int struct{ x lv1Int }

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	var o lv2Int
	o.x.a = source()
	o.x.b = 20
	sink(o.x.a)
}

func ctrl_int() {rt.P("fixture.go:18:6 ctrl_int")
	var o lv2Int
	o.x.a = source()
	o.x.b = 20
	sink(o.x.b)
}

type lv1String struct{ a, b string }

type lv2String struct{ x lv1String }

func flow_string() {rt.P("fixture.go:29:6 flow_string")
	var o lv2String
	o.x.a = sourceString()
	o.x.b = "c20"
	sinkString(o.x.a)
}

func ctrl_string() {rt.P("fixture.go:36:6 ctrl_string")
	var o lv2String
	o.x.a = sourceString()
	o.x.b = "c20"
	sinkString(o.x.b)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
