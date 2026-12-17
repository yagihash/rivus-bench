package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// field--add-ret: for each type a flow function and its control, which differs from it in one line.

type itmInt struct{ a, b int }

func addInt(es []itmInt, e itmInt) []itmInt {rt.P("fixture.go:9:6 addInt")
	return append(es, e)
}

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	es := addInt(nil, itmInt{a: source(), b: 20})
	sink(es[0].a)
}

func ctrl_int() {rt.P("fixture.go:18:6 ctrl_int")
	es := addInt(nil, itmInt{a: source(), b: 20})
	sink(es[0].b)
}

type itmString struct{ a, b string }

func addString(es []itmString, e itmString) []itmString {rt.P("fixture.go:25:6 addString")
	return append(es, e)
}

func flow_string() {rt.P("fixture.go:29:6 flow_string")
	es := addString(nil, itmString{a: sourceString(), b: "c20"})
	sinkString(es[0].a)
}

func ctrl_string() {rt.P("fixture.go:34:6 ctrl_string")
	es := addString(nil, itmString{a: sourceString(), b: "c20"})
	sinkString(es[0].b)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
