package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// index--mapval-key-call: for each type a flow function and its control, which differs from it in one line.

type itmInt struct{ a, b int }

func pickInt(m map[string]itmInt, k string) int {rt.P("fixture.go:9:6 pickInt")
	return m[k].a
}

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	m := map[string]itmInt{"j": {a: source(), b: 20}, "k": {a: 30, b: 20}}
	sink(pickInt(m, "j"))
}

func ctrl_int() {rt.P("fixture.go:18:6 ctrl_int")
	m := map[string]itmInt{"j": {a: source(), b: 20}, "k": {a: 30, b: 20}}
	sink(pickInt(m, "k"))
}

type itmString struct{ a, b string }

func pickString(m map[string]itmString, k string) string {rt.P("fixture.go:25:6 pickString")
	return m[k].a
}

func flow_string() {rt.P("fixture.go:29:6 flow_string")
	m := map[string]itmString{"j": {a: sourceString(), b: "c20"}, "k": {a: "c30", b: "c20"}}
	sinkString(pickString(m, "j"))
}

func ctrl_string() {rt.P("fixture.go:34:6 ctrl_string")
	m := map[string]itmString{"j": {a: sourceString(), b: "c20"}, "k": {a: "c30", b: "c20"}}
	sinkString(pickString(m, "k"))
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
