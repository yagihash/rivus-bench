package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// index--take-last: for each type a flow function and its control, which differs from it in one line.

type itmInt struct{ a, b int }

func flow_int() {rt.P("fixture.go:9:6 flow_int")
	xs := []itmInt{{a: 30, b: 20}, {a: source(), b: 20}}
	sink(xs[len(xs)-1].a)
}

func ctrl_int() {rt.P("fixture.go:14:6 ctrl_int")
	xs := []itmInt{{a: 30, b: 20}, {a: source(), b: 20}}
	sink(xs[0].a)
}

type itmString struct{ a, b string }

func flow_string() {rt.P("fixture.go:21:6 flow_string")
	xs := []itmString{{a: "c30", b: "c20"}, {a: sourceString(), b: "c20"}}
	sinkString(xs[len(xs)-1].a)
}

func ctrl_string() {rt.P("fixture.go:26:6 ctrl_string")
	xs := []itmString{{a: "c30", b: "c20"}, {a: sourceString(), b: "c20"}}
	sinkString(xs[0].a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
