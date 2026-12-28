package main

import (
	"cmp"
	"slices"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// index--param-max-fld: for each type a flow function and its control, which differs from it in one line.

type itmInt struct {
	a int
	k int
}

func maxFldInt(es []itmInt) int {rt.P("fixture.go:17:6 maxFldInt")
	return slices.MaxFunc(es, func(x, y itmInt) int {rt.P("fixture.go:18:28 func-lit")
		return cmp.Compare(x.k, y.k)
	}).a
}

func flow_int() {rt.P("fixture.go:23:6 flow_int")
	sink(maxFldInt([]itmInt{{a: 20, k: 1}, {a: source(), k: 3}, {a: 20, k: 2}}))
}

func ctrl_int() {rt.P("fixture.go:27:6 ctrl_int")
	sink(maxFldInt([]itmInt{{a: source(), k: 1}, {a: 20, k: 3}, {a: 20, k: 2}}))
}

type itmString struct {
	a string
	k int
}

func maxFldString(es []itmString) string {rt.P("fixture.go:36:6 maxFldString")
	return slices.MaxFunc(es, func(x, y itmString) int {rt.P("fixture.go:37:28 func-lit")
		return cmp.Compare(x.k, y.k)
	}).a
}

func flow_string() {rt.P("fixture.go:42:6 flow_string")
	sinkString(maxFldString([]itmString{{a: "c20", k: 1}, {a: sourceString(), k: 3}, {a: "c20", k: 2}}))
}

func ctrl_string() {rt.P("fixture.go:46:6 ctrl_string")
	sinkString(maxFldString([]itmString{{a: sourceString(), k: 1}, {a: "c20", k: 3}, {a: "c20", k: 2}}))
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
