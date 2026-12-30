package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--type-array: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

type ArrInt [2]*objInt

func putInt(x ArrInt, v int) {rt.P("fixture.go:11:6 putInt")
	x[0].a = v
}

func flow_int() {rt.P("fixture.go:15:6 flow_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	o3 := &objInt{a: 30}
	putInt(ArrInt{o, o3}, s)
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:25:6 ctrl_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	o3 := &objInt{a: 30}
	putInt(ArrInt{o, o3}, s)
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:35:6 ctrl2_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	o3 := &objInt{a: 30}
	putInt(ArrInt{o, o3}, k)
	sink(o.a)
}

type objString struct{ a string }

type ArrString [2]*objString

func putString(x ArrString, v string) {rt.P("fixture.go:49:6 putString")
	x[0].a = v
}

func flow_string() {rt.P("fixture.go:53:6 flow_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	o3 := &objString{a: "c30"}
	putString(ArrString{o, o3}, s)
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:63:6 ctrl_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	o3 := &objString{a: "c30"}
	putString(ArrString{o, o3}, s)
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:73:6 ctrl2_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	o3 := &objString{a: "c30"}
	putString(ArrString{o, o3}, k)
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
