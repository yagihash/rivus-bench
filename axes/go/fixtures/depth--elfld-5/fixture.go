package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// depth--elfld-5: for each type a flow function and its control, which differs from it in one line.

type lv1Int struct{ a, b int }

type lv2Int struct{ x lv1Int }

type lv3Int struct{ x lv2Int }

type lv4Int struct{ x lv3Int }

type lv5Int struct{ x lv4Int }

func flow_int() {rt.P("fixture.go:17:6 flow_int")
	xs := make([]lv5Int, 2)
	xs[0].x.x.x.x.a = source()
	xs[0].x.x.x.x.b = 20
	sink(xs[0].x.x.x.x.a)
}

func ctrl_int() {rt.P("fixture.go:24:6 ctrl_int")
	xs := make([]lv5Int, 2)
	xs[0].x.x.x.x.a = source()
	xs[0].x.x.x.x.b = 20
	sink(xs[0].x.x.x.x.b)
}

type lv1String struct{ a, b string }

type lv2String struct{ x lv1String }

type lv3String struct{ x lv2String }

type lv4String struct{ x lv3String }

type lv5String struct{ x lv4String }

func flow_string() {rt.P("fixture.go:41:6 flow_string")
	xs := make([]lv5String, 2)
	xs[0].x.x.x.x.a = sourceString()
	xs[0].x.x.x.x.b = "c20"
	sinkString(xs[0].x.x.x.x.a)
}

func ctrl_string() {rt.P("fixture.go:48:6 ctrl_string")
	xs := make([]lv5String, 2)
	xs[0].x.x.x.x.a = sourceString()
	xs[0].x.x.x.x.b = "c20"
	sinkString(xs[0].x.x.x.x.b)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
