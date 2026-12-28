package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// index--param-mapval-fld: for each type a flow function and its control, which differs from it in one line.

type itmInt struct{ a, b int }

func mapValInt(m, n map[string]itmInt) int {rt.P("fixture.go:9:6 mapValInt")
	for _, v := range m {
		return v.a
	}
	return 30
}

func flow_int() {rt.P("fixture.go:16:6 flow_int")
	m := map[string]itmInt{"x": {a: source(), b: 20}}
	n := map[string]itmInt{"y": {a: 30, b: 20}}
	sink(mapValInt(m, n))
}

func ctrl_int() {rt.P("fixture.go:22:6 ctrl_int")
	m := map[string]itmInt{"x": {a: 20, b: source()}}
	n := map[string]itmInt{"y": {a: 30, b: 20}}
	sink(mapValInt(m, n))
}

type itmString struct{ a, b string }

func mapValString(m, n map[string]itmString) string {rt.P("fixture.go:30:6 mapValString")
	for _, v := range m {
		return v.a
	}
	return "c30"
}

func flow_string() {rt.P("fixture.go:37:6 flow_string")
	m := map[string]itmString{"x": {a: sourceString(), b: "c20"}}
	n := map[string]itmString{"y": {a: "c30", b: "c20"}}
	sinkString(mapValString(m, n))
}

func ctrl_string() {rt.P("fixture.go:43:6 ctrl_string")
	m := map[string]itmString{"x": {a: "c20", b: sourceString()}}
	n := map[string]itmString{"y": {a: "c30", b: "c20"}}
	sinkString(mapValString(m, n))
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
