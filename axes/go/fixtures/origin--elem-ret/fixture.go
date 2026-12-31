package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--elem-ret: for each type a flow function and two controls, each of which differs from it in one line.

type EInt struct{ b int }

func pickInt(q []*EInt) *EInt {rt.P("fixture.go:9:6 pickInt")
	return q[0]
}

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	s, k := source(), 20
	_, _ = s, k
	m := []*EInt{{b: 30}, {b: 30}}
	pickInt(m).b = s
	sink(m[0].b)
}

func ctrl_int() {rt.P("fixture.go:21:6 ctrl_int")
	s, k := source(), 20
	_, _ = s, k
	m := []*EInt{{b: 30}, {b: 30}}
	pickInt(m).b = s
	sink(m[1].b)
}

func ctrl2_int() {rt.P("fixture.go:29:6 ctrl2_int")
	s, k := source(), 20
	_, _ = s, k
	m := []*EInt{{b: 30}, {b: 30}}
	pickInt(m).b = k
	sink(m[0].b)
}

type EString struct{ b string }

func pickString(q []*EString) *EString {rt.P("fixture.go:39:6 pickString")
	return q[0]
}

func flow_string() {rt.P("fixture.go:43:6 flow_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	m := []*EString{{b: "c30"}, {b: "c30"}}
	pickString(m).b = s
	sinkString(m[0].b)
}

func ctrl_string() {rt.P("fixture.go:51:6 ctrl_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	m := []*EString{{b: "c30"}, {b: "c30"}}
	pickString(m).b = s
	sinkString(m[1].b)
}

func ctrl2_string() {rt.P("fixture.go:59:6 ctrl2_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	m := []*EString{{b: "c30"}, {b: "c30"}}
	pickString(m).b = k
	sinkString(m[0].b)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
