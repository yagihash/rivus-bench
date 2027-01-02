package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--link-arg: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

type BInt struct{ o *objInt }

func linkInt(b *BInt, o *objInt) {rt.P("fixture.go:11:6 linkInt")
	b.o = o
}

func doInt(f func(*BInt, *objInt), b *BInt, o *objInt) {rt.P("fixture.go:15:6 doInt")
	f(b, o)
}

func flow_int() {rt.P("fixture.go:19:6 flow_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	b := &BInt{}
	doInt(linkInt, b, o)
	b.o.a = s
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:30:6 ctrl_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	b := &BInt{}
	doInt(linkInt, b, o)
	b.o.a = s
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:41:6 ctrl2_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	b := &BInt{}
	doInt(linkInt, b, o)
	b.o.a = k
	sink(o.a)
}

type objString struct{ a string }

type BString struct{ o *objString }

func linkString(b *BString, o *objString) {rt.P("fixture.go:56:6 linkString")
	b.o = o
}

func doString(f func(*BString, *objString), b *BString, o *objString) {rt.P("fixture.go:60:6 doString")
	f(b, o)
}

func flow_string() {rt.P("fixture.go:64:6 flow_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	b := &BString{}
	doString(linkString, b, o)
	b.o.a = s
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:75:6 ctrl_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	b := &BString{}
	doString(linkString, b, o)
	b.o.a = s
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:86:6 ctrl2_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	b := &BString{}
	doString(linkString, b, o)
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
