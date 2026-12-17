package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// field--wrap-option: for each type a flow function and its control, which differs from it in one line.

type itmInt struct{ a, b int }

func flow_int() {rt.P("fixture.go:9:6 flow_int")
	m := map[string]*itmInt{"k": {a: source(), b: 20}}
	var o *itmInt = m["k"]
	if o != nil {
		sink(o.a)
	}
}

func ctrl_int() {rt.P("fixture.go:17:6 ctrl_int")
	m := map[string]*itmInt{"k": {a: source(), b: 20}}
	var o *itmInt = m["k"]
	if o != nil {
		sink(o.b)
	}
}

type itmString struct{ a, b string }

func flow_string() {rt.P("fixture.go:27:6 flow_string")
	m := map[string]*itmString{"k": {a: sourceString(), b: "c20"}}
	var o *itmString = m["k"]
	if o != nil {
		sinkString(o.a)
	}
}

func ctrl_string() {rt.P("fixture.go:35:6 ctrl_string")
	m := map[string]*itmString{"k": {a: sourceString(), b: "c20"}}
	var o *itmString = m["k"]
	if o != nil {
		sinkString(o.b)
	}
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
