package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--elem-method-addr: for each type a flow function and two controls, each of which differs from it in one line.

type EInt struct{ b int }

type LInt struct{ es []EInt }

func (t *LInt) at(i int) *EInt {rt.P("fixture.go:11:16 LInt.at")
	return &t.es[i]
}

func flow_int() {rt.P("fixture.go:15:6 flow_int")
	s, k := source(), 20
	_, _ = s, k
	t := &LInt{[]EInt{{b: 30}, {b: 30}}}
	t.at(0).b = s
	sink(t.es[0].b)
}

func ctrl_int() {rt.P("fixture.go:23:6 ctrl_int")
	s, k := source(), 20
	_, _ = s, k
	t := &LInt{[]EInt{{b: 30}, {b: 30}}}
	t.at(0).b = s
	sink(t.es[1].b)
}

func ctrl2_int() {rt.P("fixture.go:31:6 ctrl2_int")
	s, k := source(), 20
	_, _ = s, k
	t := &LInt{[]EInt{{b: 30}, {b: 30}}}
	t.at(0).b = k
	sink(t.es[0].b)
}

type EString struct{ b string }

type LString struct{ es []EString }

func (t *LString) at(i int) *EString {rt.P("fixture.go:43:19 LString.at")
	return &t.es[i]
}

func flow_string() {rt.P("fixture.go:47:6 flow_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	t := &LString{[]EString{{b: "c30"}, {b: "c30"}}}
	t.at(0).b = s
	sinkString(t.es[0].b)
}

func ctrl_string() {rt.P("fixture.go:55:6 ctrl_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	t := &LString{[]EString{{b: "c30"}, {b: "c30"}}}
	t.at(0).b = s
	sinkString(t.es[1].b)
}

func ctrl2_string() {rt.P("fixture.go:63:6 ctrl2_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	t := &LString{[]EString{{b: "c30"}, {b: "c30"}}}
	t.at(0).b = k
	sinkString(t.es[0].b)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
