package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// depth--elfld-2: for each type a flow function and its control, which differs from it in one line.

type lv1Int struct{ a, b int }

type lv2Int struct{ x lv1Int }

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	xs := make([]lv2Int, 2)
	xs[0].x.a = source()
	xs[0].x.b = 20
	sink(xs[0].x.a)
}

func ctrl_int() {rt.P("fixture.go:18:6 ctrl_int")
	xs := make([]lv2Int, 2)
	xs[0].x.a = source()
	xs[0].x.b = 20
	sink(xs[0].x.b)
}

type lv1String struct{ a, b string }

type lv2String struct{ x lv1String }

func flow_string() {rt.P("fixture.go:29:6 flow_string")
	xs := make([]lv2String, 2)
	xs[0].x.a = sourceString()
	xs[0].x.b = "c20"
	sinkString(xs[0].x.a)
}

func ctrl_string() {rt.P("fixture.go:36:6 ctrl_string")
	xs := make([]lv2String, 2)
	xs[0].x.a = sourceString()
	xs[0].x.b = "c20"
	sinkString(xs[0].x.b)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
