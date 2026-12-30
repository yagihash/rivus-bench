package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--ctor-val-repack: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

type AInt struct{ o *objInt }

func mkAInt(o *objInt) AInt {rt.P("fixture.go:11:6 mkAInt")
	return AInt{o}
}

type BInt struct{ o *objInt }

func newBInt(o *objInt) *BInt {rt.P("fixture.go:17:6 newBInt")
	a := mkAInt(o)
	return &BInt{a.o}
}

func flow_int() {rt.P("fixture.go:22:6 flow_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	b := newBInt(o)
	b.o.a = s
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:32:6 ctrl_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	b := newBInt(o)
	b.o.a = s
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:42:6 ctrl2_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	b := newBInt(o)
	b.o.a = k
	sink(o.a)
}

type objString struct{ a string }

type AString struct{ o *objString }

func mkAString(o *objString) AString {rt.P("fixture.go:56:6 mkAString")
	return AString{o}
}

type BString struct{ o *objString }

func newBString(o *objString) *BString {rt.P("fixture.go:62:6 newBString")
	a := mkAString(o)
	return &BString{a.o}
}

func flow_string() {rt.P("fixture.go:67:6 flow_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	b := newBString(o)
	b.o.a = s
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:77:6 ctrl_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	b := newBString(o)
	b.o.a = s
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:87:6 ctrl2_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	b := newBString(o)
	b.o.a = k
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
