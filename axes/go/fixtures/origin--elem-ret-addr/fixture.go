package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--elem-ret-addr: for each type a flow function and two controls, each of which differs from it in one line.

type EInt struct{ b int }

func atInt(xs []EInt, i int) *EInt {rt.P("fixture.go:9:6 atInt")
	return &xs[i]
}

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	s, k := source(), 20
	_, _ = s, k
	xs := []EInt{{b: 30}, {b: 30}}
	atInt(xs, 0).b = s
	sink(xs[0].b)
}

func ctrl_int() {rt.P("fixture.go:21:6 ctrl_int")
	s, k := source(), 20
	_, _ = s, k
	xs := []EInt{{b: 30}, {b: 30}}
	atInt(xs, 0).b = s
	sink(xs[1].b)
}

func ctrl2_int() {rt.P("fixture.go:29:6 ctrl2_int")
	s, k := source(), 20
	_, _ = s, k
	xs := []EInt{{b: 30}, {b: 30}}
	atInt(xs, 0).b = k
	sink(xs[0].b)
}

type EString struct{ b string }

func atString(xs []EString, i int) *EString {rt.P("fixture.go:39:6 atString")
	return &xs[i]
}

func flow_string() {rt.P("fixture.go:43:6 flow_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	xs := []EString{{b: "c30"}, {b: "c30"}}
	atString(xs, 0).b = s
	sinkString(xs[0].b)
}

func ctrl_string() {rt.P("fixture.go:51:6 ctrl_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	xs := []EString{{b: "c30"}, {b: "c30"}}
	atString(xs, 0).b = s
	sinkString(xs[1].b)
}

func ctrl2_string() {rt.P("fixture.go:59:6 ctrl2_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	xs := []EString{{b: "c30"}, {b: "c30"}}
	atString(xs, 0).b = k
	sinkString(xs[0].b)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
