package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--link-two: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

type BInt struct{ o *objInt }

func (b *BInt) set(o *objInt) {rt.P("fixture.go:11:16 BInt.set")
	b.o = o
}

func (b *BInt) Set(o *objInt) {rt.P("fixture.go:15:16 BInt.Set")
	b.set(o)
}

func flow_int() {rt.P("fixture.go:19:6 flow_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	b := &BInt{}
	b.Set(o)
	b.o.a = s
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:30:6 ctrl_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	b := &BInt{}
	b.Set(o)
	b.o.a = s
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:41:6 ctrl2_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	b := &BInt{}
	b.Set(o)
	b.o.a = k
	sink(o.a)
}

type objString struct{ a string }

type BString struct{ o *objString }

func (b *BString) set(o *objString) {rt.P("fixture.go:56:19 BString.set")
	b.o = o
}

func (b *BString) Set(o *objString) {rt.P("fixture.go:60:19 BString.Set")
	b.set(o)
}

func flow_string() {rt.P("fixture.go:64:6 flow_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	b := &BString{}
	b.Set(o)
	b.o.a = s
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:75:6 ctrl_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	b := &BString{}
	b.Set(o)
	b.o.a = s
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:86:6 ctrl2_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	b := &BString{}
	b.Set(o)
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
