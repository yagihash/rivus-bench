package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--link-impls: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

type BInt struct{ o *objInt }

type SInt interface{ Set(*objInt) }

type B2Int struct{ o *objInt }

func (b *BInt) Set(o *objInt) {rt.P("fixture.go:15:16 BInt.Set")
	b.o = o
}

func (b *B2Int) Set(o *objInt) {rt.P("fixture.go:19:17 B2Int.Set")
	b.o = o
}

func flow_int() {rt.P("fixture.go:23:6 flow_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	b := &BInt{}
	var x SInt = b
	x.Set(o)
	var y SInt = &B2Int{}
	y.Set(o2)
	b.o.a = s
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:37:6 ctrl_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	b := &BInt{}
	var x SInt = b
	x.Set(o)
	var y SInt = &B2Int{}
	y.Set(o2)
	b.o.a = s
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:51:6 ctrl2_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	b := &BInt{}
	var x SInt = b
	x.Set(o)
	var y SInt = &B2Int{}
	y.Set(o2)
	b.o.a = k
	sink(o.a)
}

type objString struct{ a string }

type BString struct{ o *objString }

type SString interface{ Set(*objString) }

type B2String struct{ o *objString }

func (b *BString) Set(o *objString) {rt.P("fixture.go:73:19 BString.Set")
	b.o = o
}

func (b *B2String) Set(o *objString) {rt.P("fixture.go:77:20 B2String.Set")
	b.o = o
}

func flow_string() {rt.P("fixture.go:81:6 flow_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	b := &BString{}
	var x SString = b
	x.Set(o)
	var y SString = &B2String{}
	y.Set(o2)
	b.o.a = s
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:95:6 ctrl_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	b := &BString{}
	var x SString = b
	x.Set(o)
	var y SString = &B2String{}
	y.Set(o2)
	b.o.a = s
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:109:6 ctrl2_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	b := &BString{}
	var x SString = b
	x.Set(o)
	var y SString = &B2String{}
	y.Set(o2)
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
