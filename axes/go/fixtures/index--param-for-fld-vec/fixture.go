package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// index--param-for-fld-vec: for each type a flow function and its control, which differs from it in one line.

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
	var es []itmInt
	es = append(es, itmInt{a: source(), b: 20})
	sink(readForInt(es))
}

func ctrl_int() {rt.P("fixture.go:25:6 ctrl_int")
	var es []itmInt
	es = append(es, itmInt{a: 20, b: source()})
	sink(readForInt(es))
}

type itmString struct {
	a string
	b string
}

func readForString(es []itmString) string {rt.P("fixture.go:36:6 readForString")
	for _, e := range es {
		return e.a
	}
	return "c30"
}

func flow_string() {rt.P("fixture.go:43:6 flow_string")
	var es []itmString
	es = append(es, itmString{a: sourceString(), b: "c20"})
	sinkString(readForString(es))
}

func ctrl_string() {rt.P("fixture.go:49:6 ctrl_string")
	var es []itmString
	es = append(es, itmString{a: "c20", b: sourceString()})
	sinkString(readForString(es))
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
