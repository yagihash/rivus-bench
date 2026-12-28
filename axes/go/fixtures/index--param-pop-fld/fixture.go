package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// index--param-pop-fld: for each type a flow function and its control, which differs from it in one line.

type itmInt struct{ a int }

func popFldInt(es []itmInt) int {rt.P("fixture.go:9:6 popFldInt")
	e := es[len(es)-1]
	es = es[:len(es)-1]
	return e.a
}

func flow_int() {rt.P("fixture.go:15:6 flow_int")
	sink(popFldInt([]itmInt{{a: 20}, {a: source()}}))
}

func ctrl_int() {rt.P("fixture.go:19:6 ctrl_int")
	sink(popFldInt([]itmInt{{a: source()}, {a: 20}}))
}

type itmString struct{ a string }

func popFldString(es []itmString) string {rt.P("fixture.go:25:6 popFldString")
	e := es[len(es)-1]
	es = es[:len(es)-1]
	return e.a
}

func flow_string() {rt.P("fixture.go:31:6 flow_string")
	sinkString(popFldString([]itmString{{a: "c20"}, {a: sourceString()}}))
}

func ctrl_string() {rt.P("fixture.go:35:6 ctrl_string")
	sinkString(popFldString([]itmString{{a: sourceString()}, {a: "c20"}}))
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
