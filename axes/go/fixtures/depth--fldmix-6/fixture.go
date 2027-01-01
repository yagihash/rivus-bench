package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// depth--fldmix-6: for each type a flow function and two controls, each of which differs from it in one line.

type lv1Int struct{ a, b int }

type lv2Int struct{ x lv1Int }

type lv5Int struct{ m map[string][]lv2Int }

type lv6Int struct{ x lv5Int }

func flow_int() {rt.P("fixture.go:15:6 flow_int")
	s, k := source(), 20
	_, _ = s, k
	var o lv6Int
	o.x.m = map[string][]lv2Int{"k": {{}}}
	o.x.m["k"][0].x.a = s
	o.x.m["k"][0].x.b = k
	sink(o.x.m["k"][0].x.a)
}

func ctrl_int() {rt.P("fixture.go:25:6 ctrl_int")
	s, k := source(), 20
	_, _ = s, k
	var o lv6Int
	o.x.m = map[string][]lv2Int{"k": {{}}}
	o.x.m["k"][0].x.a = s
	o.x.m["k"][0].x.b = k
	sink(o.x.m["k"][0].x.b)
}

func ctrl2_int() {rt.P("fixture.go:35:6 ctrl2_int")
	s, k := source(), 20
	_, _ = s, k
	var o lv6Int
	o.x.m = map[string][]lv2Int{"k": {{}}}
	o.x.m["k"][0].x.a = k
	o.x.m["k"][0].x.b = k
	sink(o.x.m["k"][0].x.a)
}

type lv1String struct{ a, b string }

type lv2String struct{ x lv1String }

type lv5String struct{ m map[string][]lv2String }

type lv6String struct{ x lv5String }

func flow_string() {rt.P("fixture.go:53:6 flow_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	var o lv6String
	o.x.m = map[string][]lv2String{"k": {{}}}
	o.x.m["k"][0].x.a = s
	o.x.m["k"][0].x.b = k
	sinkString(o.x.m["k"][0].x.a)
}

func ctrl_string() {rt.P("fixture.go:63:6 ctrl_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	var o lv6String
	o.x.m = map[string][]lv2String{"k": {{}}}
	o.x.m["k"][0].x.a = s
	o.x.m["k"][0].x.b = k
	sinkString(o.x.m["k"][0].x.b)
}

func ctrl2_string() {rt.P("fixture.go:73:6 ctrl2_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	var o lv6String
	o.x.m = map[string][]lv2String{"k": {{}}}
	o.x.m["k"][0].x.a = k
	o.x.m["k"][0].x.b = k
	sinkString(o.x.m["k"][0].x.a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
