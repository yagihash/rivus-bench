package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--put-any: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

func fillInt(q []any, o *objInt) {rt.P("fixture.go:9:6 fillInt")
	q[0] = o
}

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	q := make([]any, 1)
	fillInt(q, o)
	q[0].(*objInt).a = s
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:24:6 ctrl_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	q := make([]any, 1)
	fillInt(q, o)
	q[0].(*objInt).a = s
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:35:6 ctrl2_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	q := make([]any, 1)
	fillInt(q, o)
	q[0].(*objInt).a = k
	sink(o.a)
}

type objString struct{ a string }

func fillString(q []any, o *objString) {rt.P("fixture.go:48:6 fillString")
	q[0] = o
}

func flow_string() {rt.P("fixture.go:52:6 flow_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	q := make([]any, 1)
	fillString(q, o)
	q[0].(*objString).a = s
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:63:6 ctrl_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	q := make([]any, 1)
	fillString(q, o)
	q[0].(*objString).a = s
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:74:6 ctrl2_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	q := make([]any, 1)
	fillString(q, o)
	q[0].(*objString).a = k
	sinkString(o.a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
