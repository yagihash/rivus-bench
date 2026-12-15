package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// depth--elfld-1: for each type a flow function and its control, which differs from it in one line.

type lv1Int struct{ a, b int }

func flow_int() {rt.P("fixture.go:9:6 flow_int")
	xs := make([]lv1Int, 2)
	xs[0].a = source()
	xs[0].b = 20
	sink(xs[0].a)
}

func ctrl_int() {rt.P("fixture.go:16:6 ctrl_int")
	xs := make([]lv1Int, 2)
	xs[0].a = source()
	xs[0].b = 20
	sink(xs[0].b)
}

type lv1String struct{ a, b string }

func flow_string() {rt.P("fixture.go:25:6 flow_string")
	xs := make([]lv1String, 2)
	xs[0].a = sourceString()
	xs[0].b = "c20"
	sinkString(xs[0].a)
}

func ctrl_string() {rt.P("fixture.go:32:6 ctrl_string")
	xs := make([]lv1String, 2)
	xs[0].a = sourceString()
	xs[0].b = "c20"
	sinkString(xs[0].b)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
