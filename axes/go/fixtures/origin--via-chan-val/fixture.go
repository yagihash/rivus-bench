package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--via-chan-val: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

type PInt interface{ Put(int) }

type VVInt struct{ o *objInt }

func (v VVInt) Put(s int) {rt.P("fixture.go:13:16 VVInt.Put")
	v.o.a = s
}

func flow_int() {rt.P("fixture.go:17:6 flow_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	var p PInt = VVInt{o}
	c := make(chan PInt, 1)
	c <- p
	(<-c).Put(s)
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:29:6 ctrl_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	var p PInt = VVInt{o}
	c := make(chan PInt, 1)
	c <- p
	(<-c).Put(s)
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:41:6 ctrl2_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	var p PInt = VVInt{o}
	c := make(chan PInt, 1)
	c <- p
	(<-c).Put(k)
	sink(o.a)
}

type objString struct{ a string }

type PString interface{ Put(string) }

type VVString struct{ o *objString }

func (v VVString) Put(s string) {rt.P("fixture.go:59:19 VVString.Put")
	v.o.a = s
}

func flow_string() {rt.P("fixture.go:63:6 flow_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	var p PString = VVString{o}
	c := make(chan PString, 1)
	c <- p
	(<-c).Put(s)
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:75:6 ctrl_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	var p PString = VVString{o}
	c := make(chan PString, 1)
	c <- p
	(<-c).Put(s)
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:87:6 ctrl2_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	var p PString = VVString{o}
	c := make(chan PString, 1)
	c <- p
	(<-c).Put(k)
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
