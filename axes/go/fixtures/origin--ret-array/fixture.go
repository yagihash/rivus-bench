package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--ret-array: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

type XInt struct{ o *objInt }

func pairInt(x XInt) [2]*objInt {rt.P("fixture.go:11:6 pairInt")
	return [2]*objInt{x.o, nil}
}

func flow_int() {rt.P("fixture.go:15:6 flow_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	pairInt(XInt{o})[0].a = s
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:24:6 ctrl_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	pairInt(XInt{o})[0].a = s
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:33:6 ctrl2_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	pairInt(XInt{o})[0].a = k
	sink(o.a)
}

type objString struct{ a string }

type XString struct{ o *objString }

func pairString(x XString) [2]*objString {rt.P("fixture.go:46:6 pairString")
	return [2]*objString{x.o, nil}
}

func flow_string() {rt.P("fixture.go:50:6 flow_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	pairString(XString{o})[0].a = s
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:59:6 ctrl_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	pairString(XString{o})[0].a = s
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:68:6 ctrl2_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	pairString(XString{o})[0].a = k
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
