package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// depth--fld-1: for each type a flow function and its control, which differs from it in one line.

type lv1Int struct{ a, b int }

func flow_int() {rt.P("fixture.go:9:6 flow_int")
	var o lv1Int
	o.a = source()
	o.b = 20
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:16:6 ctrl_int")
	var o lv1Int
	o.a = source()
	o.b = 20
	sink(o.b)
}

type lv1String struct{ a, b string }

func flow_string() {rt.P("fixture.go:25:6 flow_string")
	var o lv1String
	o.a = sourceString()
	o.b = "c20"
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:32:6 ctrl_string")
	var o lv1String
	o.a = sourceString()
	o.b = "c20"
	sinkString(o.b)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
