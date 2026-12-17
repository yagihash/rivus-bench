package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// combo--elem-alias-two: for each type a flow function and its control, which differs from it in one line.

type itmInt struct{ a, b int }

func flow_int() {rt.P("fixture.go:9:6 flow_int")
	xs := []itmInt{{a: 30, b: 20}, {a: 30, b: 20}}
	p := &xs[0]
	q := &xs[0]
	p.a = source()
	sink(q.a)
}

func ctrl_int() {rt.P("fixture.go:17:6 ctrl_int")
	xs := []itmInt{{a: 30, b: 20}, {a: 30, b: 20}}
	p := &xs[0]
	q := &xs[0]
	p.a = source()
	sink(q.b)
}

type itmString struct{ a, b string }

func flow_string() {rt.P("fixture.go:27:6 flow_string")
	xs := []itmString{{a: "c30", b: "c20"}, {a: "c30", b: "c20"}}
	p := &xs[0]
	q := &xs[0]
	p.a = sourceString()
	sinkString(q.a)
}

func ctrl_string() {rt.P("fixture.go:35:6 ctrl_string")
	xs := []itmString{{a: "c30", b: "c20"}, {a: "c30", b: "c20"}}
	p := &xs[0]
	q := &xs[0]
	p.a = sourceString()
	sinkString(q.b)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
