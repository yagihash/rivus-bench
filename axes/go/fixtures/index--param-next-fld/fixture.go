package main

import (
	"iter"
	"slices"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// index--param-next-fld: for each type a flow function and its control, which differs from it in one line.

type itmInt struct {
	a int
	b int
}

func readNextInt(es []itmInt) int {rt.P("fixture.go:17:6 readNextInt")
	next, stop := iter.Pull(slices.Values(es))
	defer stop()
	e, ok := next()
	if ok {
		return e.a
	}
	return 30
}

func flow_int() {rt.P("fixture.go:27:6 flow_int")
	sink(readNextInt([]itmInt{{a: source(), b: 20}}))
}

func ctrl_int() {rt.P("fixture.go:31:6 ctrl_int")
	sink(readNextInt([]itmInt{{a: 20, b: source()}}))
}

type itmString struct {
	a string
	b string
}

func readNextString(es []itmString) string {rt.P("fixture.go:40:6 readNextString")
	next, stop := iter.Pull(slices.Values(es))
	defer stop()
	e, ok := next()
	if ok {
		return e.a
	}
	return "c30"
}

func flow_string() {rt.P("fixture.go:50:6 flow_string")
	sinkString(readNextString([]itmString{{a: sourceString(), b: "c20"}}))
}

func ctrl_string() {rt.P("fixture.go:54:6 ctrl_string")
	sinkString(readNextString([]itmString{{a: "c20", b: sourceString()}}))
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
