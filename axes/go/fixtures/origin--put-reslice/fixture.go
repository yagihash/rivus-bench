package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--put-reslice: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

func putInt(l []*objInt, o *objInt) {rt.P("fixture.go:9:6 putInt")
	l[1:][0] = o
}

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	l := make([]*objInt, 2)
	putInt(l, o)
	l[1].a = s
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:24:6 ctrl_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	l := make([]*objInt, 2)
	putInt(l, o)
	l[1].a = s
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:35:6 ctrl2_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	l := make([]*objInt, 2)
	putInt(l, o)
	l[1].a = k
	sink(o.a)
}

type objString struct{ a string }

func putString(l []*objString, o *objString) {rt.P("fixture.go:48:6 putString")
	l[1:][0] = o
}

func flow_string() {rt.P("fixture.go:52:6 flow_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	l := make([]*objString, 2)
	putString(l, o)
	l[1].a = s
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:63:6 ctrl_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	l := make([]*objString, 2)
	putString(l, o)
	l[1].a = s
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:74:6 ctrl2_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	l := make([]*objString, 2)
	putString(l, o)
	l[1].a = k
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
