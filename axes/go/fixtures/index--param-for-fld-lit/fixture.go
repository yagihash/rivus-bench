package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// index--param-for-fld-lit: for each type a flow function and its control, which differs from it in one line.

type itmInt struct {
	a int
	b int
}

func readForInt(es []itmInt) int {rt.P("fixture.go:12:6 readForInt")
	for _, e := range es {
		return e.a
	}
	return 30
}

func flow_int() {rt.P("fixture.go:19:6 flow_int")
	sink(readForInt([]itmInt{{a: source(), b: 20}}))
}

func ctrl_int() {rt.P("fixture.go:23:6 ctrl_int")
	sink(readForInt([]itmInt{{a: 20, b: source()}}))
}

type itmString struct {
	a string
	b string
}

func readForString(es []itmString) string {rt.P("fixture.go:32:6 readForString")
	for _, e := range es {
		return e.a
	}
	return "c30"
}

func flow_string() {rt.P("fixture.go:39:6 flow_string")
	sinkString(readForString([]itmString{{a: sourceString(), b: "c20"}}))
}

func ctrl_string() {rt.P("fixture.go:43:6 ctrl_string")
	sinkString(readForString([]itmString{{a: "c20", b: sourceString()}}))
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
