package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// alias--ret-self-assign: for each type a flow function and its control, which differs from it in one line.

type objInt struct{ a int }

func (o *objInt) w(v int) *objInt {rt.P("fixture.go:9:18 objInt.w")
	o.a = v
	return o
}

func flow_int() {rt.P("fixture.go:14:6 flow_int")
	o := &objInt{a: 30}
	o = (o.w(20)).w(source())
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:20:6 ctrl_int")
	o := &objInt{a: 30}
	o = (o.w(source())).w(20)
	sink(o.a)
}

type objString struct{ a string }

func (o *objString) w(v string) *objString {rt.P("fixture.go:28:21 objString.w")
	o.a = v
	return o
}

func flow_string() {rt.P("fixture.go:33:6 flow_string")
	o := &objString{a: "c30"}
	o = (o.w("c20")).w(sourceString())
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:39:6 ctrl_string")
	o := &objString{a: "c30"}
	o = (o.w(sourceString())).w("c20")
	sinkString(o.a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
