package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--put-chan: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

func putInt(c chan *objInt, o *objInt) {rt.P("fixture.go:9:6 putInt")
	c <- o
}

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	c := make(chan *objInt, 1)
	putInt(c, o)
	(<-c).a = s
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:24:6 ctrl_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	c := make(chan *objInt, 1)
	putInt(c, o)
	(<-c).a = s
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:35:6 ctrl2_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	c := make(chan *objInt, 1)
	putInt(c, o)
	(<-c).a = k
	sink(o.a)
}

type objString struct{ a string }

func putString(c chan *objString, o *objString) {rt.P("fixture.go:48:6 putString")
	c <- o
}

func flow_string() {rt.P("fixture.go:52:6 flow_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	c := make(chan *objString, 1)
	putString(c, o)
	(<-c).a = s
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:63:6 ctrl_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	c := make(chan *objString, 1)
	putString(c, o)
	(<-c).a = s
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:74:6 ctrl2_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	c := make(chan *objString, 1)
	putString(c, o)
	(<-c).a = k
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
