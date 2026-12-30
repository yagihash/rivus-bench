package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--self-assign: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

type SInt interface{ Set(int) SInt }

type BInt struct{ o *objInt }

func (b *BInt) Set(v int) SInt {rt.P("fixture.go:13:16 BInt.Set")
	b.o.a = v
	return b
}

func flow_int() {rt.P("fixture.go:18:6 flow_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	var b SInt = &BInt{o}
	q := b
	q = q.Set(30)
	q = q.Set(30)
	q.Set(s)
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:31:6 ctrl_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	var b SInt = &BInt{o}
	q := b
	q = q.Set(30)
	q = q.Set(30)
	q.Set(s)
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:44:6 ctrl2_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	var b SInt = &BInt{o}
	q := b
	q = q.Set(30)
	q = q.Set(30)
	q.Set(k)
	sink(o.a)
}

type objString struct{ a string }

type SString interface{ Set(string) SString }

type BString struct{ o *objString }

func (b *BString) Set(v string) SString {rt.P("fixture.go:63:19 BString.Set")
	b.o.a = v
	return b
}

func flow_string() {rt.P("fixture.go:68:6 flow_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	var b SString = &BString{o}
	q := b
	q = q.Set("c30")
	q = q.Set("c30")
	q.Set(s)
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:81:6 ctrl_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	var b SString = &BString{o}
	q := b
	q = q.Set("c30")
	q = q.Set("c30")
	q.Set(s)
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:94:6 ctrl2_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	var b SString = &BString{o}
	q := b
	q = q.Set("c30")
	q = q.Set("c30")
	q.Set(k)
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
