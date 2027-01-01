package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// depth--fldmix-8: for each type a flow function and two controls, each of which differs from it in one line.

type lv1Int struct{ a, b int }

type lv2Int struct{ x lv1Int }

type lv3Int struct{ x lv2Int }

type lv6Int struct{ m map[string][]lv3Int }

type lv7Int struct{ x lv6Int }

type lv8Int struct{ x lv7Int }

func flow_int() {rt.P("fixture.go:19:6 flow_int")
	s, k := source(), 20
	_, _ = s, k
	var o lv8Int
	o.x.x.m = map[string][]lv3Int{"k": {{}}}
	o.x.x.m["k"][0].x.x.a = s
	o.x.x.m["k"][0].x.x.b = k
	sink(o.x.x.m["k"][0].x.x.a)
}

func ctrl_int() {rt.P("fixture.go:29:6 ctrl_int")
	s, k := source(), 20
	_, _ = s, k
	var o lv8Int
	o.x.x.m = map[string][]lv3Int{"k": {{}}}
	o.x.x.m["k"][0].x.x.a = s
	o.x.x.m["k"][0].x.x.b = k
	sink(o.x.x.m["k"][0].x.x.b)
}

func ctrl2_int() {rt.P("fixture.go:39:6 ctrl2_int")
	s, k := source(), 20
	_, _ = s, k
	var o lv8Int
	o.x.x.m = map[string][]lv3Int{"k": {{}}}
	o.x.x.m["k"][0].x.x.a = k
	o.x.x.m["k"][0].x.x.b = k
	sink(o.x.x.m["k"][0].x.x.a)
}

type lv1String struct{ a, b string }

type lv2String struct{ x lv1String }

type lv3String struct{ x lv2String }

type lv6String struct{ m map[string][]lv3String }

type lv7String struct{ x lv6String }

type lv8String struct{ x lv7String }

func flow_string() {rt.P("fixture.go:61:6 flow_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	var o lv8String
	o.x.x.m = map[string][]lv3String{"k": {{}}}
	o.x.x.m["k"][0].x.x.a = s
	o.x.x.m["k"][0].x.x.b = k
	sinkString(o.x.x.m["k"][0].x.x.a)
}

func ctrl_string() {rt.P("fixture.go:71:6 ctrl_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	var o lv8String
	o.x.x.m = map[string][]lv3String{"k": {{}}}
	o.x.x.m["k"][0].x.x.a = s
	o.x.x.m["k"][0].x.x.b = k
	sinkString(o.x.x.m["k"][0].x.x.b)
}

func ctrl2_string() {rt.P("fixture.go:81:6 ctrl2_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	var o lv8String
	o.x.x.m = map[string][]lv3String{"k": {{}}}
	o.x.x.m["k"][0].x.x.a = k
	o.x.x.m["k"][0].x.x.b = k
	sinkString(o.x.x.m["k"][0].x.x.a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
