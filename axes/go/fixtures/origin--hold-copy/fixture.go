package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--hold-copy: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

type CInt struct{ o *objInt }

func mkcInt(o *objInt) *CInt {rt.P("fixture.go:11:6 mkcInt")
	x := *o
	return &CInt{&x}
}

func flow_int() {rt.P("fixture.go:16:6 flow_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	c := mkcInt(o)
	c.o.a = s
	sink(c.o.a)
}

func ctrl_int() {rt.P("fixture.go:26:6 ctrl_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	c := mkcInt(o)
	c.o.a = s
	sink(o.a)
}

func ctrl2_int() {rt.P("fixture.go:36:6 ctrl2_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	c := mkcInt(o)
	c.o.a = k
	sink(c.o.a)
}

type objString struct{ a string }

type CString struct{ o *objString }

func mkcString(o *objString) *CString {rt.P("fixture.go:50:6 mkcString")
	x := *o
	return &CString{&x}
}

func flow_string() {rt.P("fixture.go:55:6 flow_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	c := mkcString(o)
	c.o.a = s
	sinkString(c.o.a)
}

func ctrl_string() {rt.P("fixture.go:65:6 ctrl_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	c := mkcString(o)
	c.o.a = s
	sinkString(o.a)
}

func ctrl2_string() {rt.P("fixture.go:75:6 ctrl2_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	c := mkcString(o)
	c.o.a = k
	sinkString(c.o.a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
