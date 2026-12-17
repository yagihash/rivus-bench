package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// combo--elem-alias-late: for each type a flow function and its control, which differs from it in one line.

type itmInt struct{ a, b int }

func flow_int() {rt.P("fixture.go:9:6 flow_int")
	xs := []itmInt{{a: 30, b: 20}, {a: 30, b: 20}}
	xs[0].a = source()
	p := &xs[0]
	sink(p.a)
}

func ctrl_int() {rt.P("fixture.go:16:6 ctrl_int")
	xs := []itmInt{{a: 30, b: 20}, {a: 30, b: 20}}
	xs[0].a = source()
	p := &xs[1]
	sink(p.a)
}

type itmString struct{ a, b string }

func flow_string() {rt.P("fixture.go:25:6 flow_string")
	xs := []itmString{{a: "c30", b: "c20"}, {a: "c30", b: "c20"}}
	xs[0].a = sourceString()
	p := &xs[0]
	sinkString(p.a)
}

func ctrl_string() {rt.P("fixture.go:32:6 ctrl_string")
	xs := []itmString{{a: "c30", b: "c20"}, {a: "c30", b: "c20"}}
	xs[0].a = sourceString()
	p := &xs[1]
	sinkString(p.a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
