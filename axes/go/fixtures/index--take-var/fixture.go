package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// index--take-var: for each type a flow function and its control, which differs from it in one line.

type itmInt struct{ a, b int }

func flow_int() {rt.P("fixture.go:9:6 flow_int")
	xs := []itmInt{{a: source(), b: 20}, {a: 30, b: 20}}
	i := len(xs) - 2
	sink(xs[i].a)
}

func ctrl_int() {rt.P("fixture.go:15:6 ctrl_int")
	xs := []itmInt{{a: source(), b: 20}, {a: 30, b: 20}}
	i := len(xs) - 1
	sink(xs[i].a)
}

type itmString struct{ a, b string }

func flow_string() {rt.P("fixture.go:23:6 flow_string")
	xs := []itmString{{a: sourceString(), b: "c20"}, {a: "c30", b: "c20"}}
	i := len(xs) - 2
	sinkString(xs[i].a)
}

func ctrl_string() {rt.P("fixture.go:29:6 ctrl_string")
	xs := []itmString{{a: sourceString(), b: "c20"}, {a: "c30", b: "c20"}}
	i := len(xs) - 1
	sinkString(xs[i].a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
