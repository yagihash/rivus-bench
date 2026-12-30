package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--val-ctor: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

type PInt interface{ Put(int) }

type VVInt struct{ o *objInt }

func (v VVInt) Put(s int) {rt.P("fixture.go:13:16 VVInt.Put")
	v.o.a = s
}

func newPInt(o *objInt) PInt {rt.P("fixture.go:17:6 newPInt")
	return VVInt{o}
}

func flow_int() {rt.P("fixture.go:21:6 flow_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	newPInt(o).Put(s)
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:30:6 ctrl_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	newPInt(o).Put(s)
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:39:6 ctrl2_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	newPInt(o).Put(k)
	sink(o.a)
}

type objString struct{ a string }

type PString interface{ Put(string) }

type VVString struct{ o *objString }

func (v VVString) Put(s string) {rt.P("fixture.go:54:19 VVString.Put")
	v.o.a = s
}

func newPString(o *objString) PString {rt.P("fixture.go:58:6 newPString")
	return VVString{o}
}

func flow_string() {rt.P("fixture.go:62:6 flow_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	newPString(o).Put(s)
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:71:6 ctrl_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	newPString(o).Put(s)
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:80:6 ctrl2_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	newPString(o).Put(k)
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
