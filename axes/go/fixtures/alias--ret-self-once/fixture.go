package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// alias--ret-self-once: for each type a flow function and its control, which differs from it in one line.

type objInt struct{ a int }

func (o *objInt) w(v int) *objInt {rt.P("fixture.go:9:18 objInt.w")
	o.a = v
	return o
}

func flow_int() {rt.P("fixture.go:14:6 flow_int")
	o := &objInt{a: 20}
	p := &objInt{a: 30}
	_ = p
	o.w(source())
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:22:6 ctrl_int")
	o := &objInt{a: 20}
	p := &objInt{a: 30}
	_ = p
	p.w(source())
	sink(o.a)
}

type objString struct{ a string }

func (o *objString) w(v string) *objString {rt.P("fixture.go:32:21 objString.w")
	o.a = v
	return o
}

func flow_string() {rt.P("fixture.go:37:6 flow_string")
	o := &objString{a: "c20"}
	p := &objString{a: "c30"}
	_ = p
	o.w(sourceString())
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:45:6 ctrl_string")
	o := &objString{a: "c20"}
	p := &objString{a: "c30"}
	_ = p
	p.w(sourceString())
	sinkString(o.a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
