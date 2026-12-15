package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// depth--fld-3: for each type a flow function and its control, which differs from it in one line.

type lv1Int struct{ a, b int }

type lv2Int struct{ x lv1Int }

type lv3Int struct{ x lv2Int }

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	var o lv3Int
	o.x.x.a = source()
	o.x.x.b = 20
	sink(o.x.x.a)
}

func ctrl_int() {rt.P("fixture.go:20:6 ctrl_int")
	var o lv3Int
	o.x.x.a = source()
	o.x.x.b = 20
	sink(o.x.x.b)
}

type lv1String struct{ a, b string }

type lv2String struct{ x lv1String }

type lv3String struct{ x lv2String }

func flow_string() {rt.P("fixture.go:33:6 flow_string")
	var o lv3String
	o.x.x.a = sourceString()
	o.x.x.b = "c20"
	sinkString(o.x.x.a)
}

func ctrl_string() {rt.P("fixture.go:40:6 ctrl_string")
	var o lv3String
	o.x.x.a = sourceString()
	o.x.x.b = "c20"
	sinkString(o.x.x.b)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
