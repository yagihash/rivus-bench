package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--ret-addr-nested: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

type MInt struct{ o *objInt }

type VInt struct{ m MInt }

func newVInt(o *objInt) *VInt {rt.P("fixture.go:13:6 newVInt")
	v := VInt{m: MInt{o}}
	return &v
}

func flow_int() {rt.P("fixture.go:18:6 flow_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	newVInt(o).m.o.a = s
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:27:6 ctrl_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	newVInt(o).m.o.a = s
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:36:6 ctrl2_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	newVInt(o).m.o.a = k
	sink(o.a)
}

type objString struct{ a string }

type MString struct{ o *objString }

type VString struct{ m MString }

func newVString(o *objString) *VString {rt.P("fixture.go:51:6 newVString")
	v := VString{m: MString{o}}
	return &v
}

func flow_string() {rt.P("fixture.go:56:6 flow_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	newVString(o).m.o.a = s
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:65:6 ctrl_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	newVString(o).m.o.a = s
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:74:6 ctrl2_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	newVString(o).m.o.a = k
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
