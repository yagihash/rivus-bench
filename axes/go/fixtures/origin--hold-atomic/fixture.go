package main

import (
	"sync/atomic"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// origin--hold-atomic: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	var x atomic.Pointer[objInt]
	x.Store(o)
	x.Load().a = s
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:24:6 ctrl_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	var x atomic.Pointer[objInt]
	x.Store(o)
	x.Load().a = s
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:35:6 ctrl2_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	var x atomic.Pointer[objInt]
	x.Store(o)
	x.Load().a = k
	sink(o.a)
}

type objString struct{ a string }

func flow_string() {rt.P("fixture.go:48:6 flow_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	var x atomic.Pointer[objString]
	x.Store(o)
	x.Load().a = s
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:59:6 ctrl_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	var x atomic.Pointer[objString]
	x.Store(o)
	x.Load().a = s
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:70:6 ctrl2_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	var x atomic.Pointer[objString]
	x.Store(o)
	x.Load().a = k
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
