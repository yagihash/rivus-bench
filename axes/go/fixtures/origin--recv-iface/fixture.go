package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--recv-iface: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

type PInt interface{ put(int) }

func (x *objInt) put(v int) {rt.P("fixture.go:11:18 objInt.put")
	x.a = v
}

func sendPInt(c chan PInt, o *objInt) {rt.P("fixture.go:15:6 sendPInt")
	c <- o
}

func flow_int() {rt.P("fixture.go:19:6 flow_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	c := make(chan PInt, 1)
	sendPInt(c, o)
	(<-c).put(s)
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:30:6 ctrl_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	c := make(chan PInt, 1)
	sendPInt(c, o)
	(<-c).put(s)
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:41:6 ctrl2_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	c := make(chan PInt, 1)
	sendPInt(c, o)
	(<-c).put(k)
	sink(o.a)
}

type objString struct{ a string }

type PString interface{ put(string) }

func (x *objString) put(v string) {rt.P("fixture.go:56:21 objString.put")
	x.a = v
}

func sendPString(c chan PString, o *objString) {rt.P("fixture.go:60:6 sendPString")
	c <- o
}

func flow_string() {rt.P("fixture.go:64:6 flow_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	c := make(chan PString, 1)
	sendPString(c, o)
	(<-c).put(s)
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:75:6 ctrl_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	c := make(chan PString, 1)
	sendPString(c, o)
	(<-c).put(s)
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:86:6 ctrl2_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	c := make(chan PString, 1)
	sendPString(c, o)
	(<-c).put(k)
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
