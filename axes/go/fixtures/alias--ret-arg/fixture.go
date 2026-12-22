package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// alias--ret-arg: for each type a flow function and its control, which differs from it in one line.

type objInt struct{ val int }

func passInt(o *objInt) *objInt {rt.P("fixture.go:9:6 passInt")
	return o
}

func dupInt(o *objInt) *objInt {rt.P("fixture.go:13:6 dupInt")
	c := *o
	return &c
}

func flow_int() {rt.P("fixture.go:18:6 flow_int")
	o := &objInt{val: 20}
	p := passInt(o)
	p.val = source()
	sink(o.val)
}

func ctrl_int() {rt.P("fixture.go:25:6 ctrl_int")
	o := &objInt{val: 20}
	p := dupInt(o)
	p.val = source()
	sink(o.val)
}

type objString struct{ val string }

func passString(o *objString) *objString {rt.P("fixture.go:34:6 passString")
	return o
}

func dupString(o *objString) *objString {rt.P("fixture.go:38:6 dupString")
	c := *o
	return &c
}

func flow_string() {rt.P("fixture.go:43:6 flow_string")
	o := &objString{val: "c20"}
	p := passString(o)
	p.val = sourceString()
	sinkString(o.val)
}

func ctrl_string() {rt.P("fixture.go:50:6 ctrl_string")
	o := &objString{val: "c20"}
	p := dupString(o)
	p.val = sourceString()
	sinkString(o.val)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
