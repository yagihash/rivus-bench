package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--self-put: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

type SInt interface {
	Self() SInt
	Put(int)
}

type BInt struct{ o *objInt }

func (b *BInt) Self() SInt {rt.P("fixture.go:16:16 BInt.Self")
	return b
}

func (b *BInt) Put(v int) {rt.P("fixture.go:20:16 BInt.Put")
	b.o.a = v
}

func flow_int() {rt.P("fixture.go:24:6 flow_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	var b SInt = &BInt{o}
	(b.Self()).Put(s)
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:34:6 ctrl_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	var b SInt = &BInt{o}
	(b.Self()).Put(s)
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:44:6 ctrl2_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	var b SInt = &BInt{o}
	(b.Self()).Put(k)
	sink(o.a)
}

type objString struct{ a string }

type SString interface {
	Self() SString
	Put(string)
}

type BString struct{ o *objString }

func (b *BString) Self() SString {rt.P("fixture.go:63:19 BString.Self")
	return b
}

func (b *BString) Put(v string) {rt.P("fixture.go:67:19 BString.Put")
	b.o.a = v
}

func flow_string() {rt.P("fixture.go:71:6 flow_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	var b SString = &BString{o}
	(b.Self()).Put(s)
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:81:6 ctrl_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	var b SString = &BString{o}
	(b.Self()).Put(s)
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:91:6 ctrl2_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	var b SString = &BString{o}
	(b.Self()).Put(k)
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
