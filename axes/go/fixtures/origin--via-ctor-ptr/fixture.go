package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--via-ctor-ptr: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

type PInt interface{ Put(int) }

type VInt struct{ o *objInt }

func (v *VInt) Put(s int) {rt.P("fixture.go:13:16 VInt.Put")
	v.o.a = s
}

type HInt struct{ p PInt }

func newHInt(p PInt) *HInt {rt.P("fixture.go:19:6 newHInt")
	return &HInt{p}
}

func flow_int() {rt.P("fixture.go:23:6 flow_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	var p PInt = &VInt{o}
	newHInt(p).p.Put(s)
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:33:6 ctrl_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	var p PInt = &VInt{o}
	newHInt(p).p.Put(s)
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:43:6 ctrl2_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	var p PInt = &VInt{o}
	newHInt(p).p.Put(k)
	sink(o.a)
}

type objString struct{ a string }

type PString interface{ Put(string) }

type VString struct{ o *objString }

func (v *VString) Put(s string) {rt.P("fixture.go:59:19 VString.Put")
	v.o.a = s
}

type HString struct{ p PString }

func newHString(p PString) *HString {rt.P("fixture.go:65:6 newHString")
	return &HString{p}
}

func flow_string() {rt.P("fixture.go:69:6 flow_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	var p PString = &VString{o}
	newHString(p).p.Put(s)
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:79:6 ctrl_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	var p PString = &VString{o}
	newHString(p).p.Put(s)
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:89:6 ctrl2_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	var p PString = &VString{o}
	newHString(p).p.Put(k)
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
