package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// combo--elem-alias-call: for each type a flow function and its control, which differs from it in one line.

type itmInt struct{ a, b int }

func atInt(xs []itmInt, i int) *itmInt {rt.P("fixture.go:9:6 atInt")
	return &xs[i]
}

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	xs := []itmInt{{a: 30, b: 20}, {a: 30, b: 20}}
	p := atInt(xs, 0)
	xs[0].a = source()
	sink(p.a)
}

func ctrl_int() {rt.P("fixture.go:20:6 ctrl_int")
	xs := []itmInt{{a: 30, b: 20}, {a: 30, b: 20}}
	p := atInt(xs, 1)
	xs[0].a = source()
	sink(p.a)
}

type itmString struct{ a, b string }

func atString(xs []itmString, i int) *itmString {rt.P("fixture.go:29:6 atString")
	return &xs[i]
}

func flow_string() {rt.P("fixture.go:33:6 flow_string")
	xs := []itmString{{a: "c30", b: "c20"}, {a: "c30", b: "c20"}}
	p := atString(xs, 0)
	xs[0].a = sourceString()
	sinkString(p.a)
}

func ctrl_string() {rt.P("fixture.go:40:6 ctrl_string")
	xs := []itmString{{a: "c30", b: "c20"}, {a: "c30", b: "c20"}}
	p := atString(xs, 1)
	xs[0].a = sourceString()
	sinkString(p.a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
