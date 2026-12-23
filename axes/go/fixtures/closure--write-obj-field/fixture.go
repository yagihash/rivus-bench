package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// closure--write-obj-field: for each type a flow function and its control, which differs from it in one line.

type objInt struct{ s, w int }

type holderInt struct{ f func(int) }

func runInt(o *objInt, a int) {rt.P("fixture.go:11:6 runInt")
	h := &holderInt{f: func(x int) {rt.P("fixture.go:12:21 func-lit")
		o.s = x
	}}
	h.f(a)
}

func keepInt(o *objInt, a int) {rt.P("fixture.go:18:6 keepInt")
	h := &holderInt{f: func(x int) {rt.P("fixture.go:19:21 func-lit")
		o.s = x
	}}
	_ = h
}

func flow_int() {rt.P("fixture.go:25:6 flow_int")
	o := &objInt{s: 20, w: 30}
	runInt(o, source())
	sink(o.s)
}

func ctrl_int() {rt.P("fixture.go:31:6 ctrl_int")
	o := &objInt{s: 20, w: 30}
	keepInt(o, source())
	sink(o.s)
}

type objString struct{ s, w string }

type holderString struct{ f func(string) }

func runString(o *objString, a string) {rt.P("fixture.go:41:6 runString")
	h := &holderString{f: func(x string) {rt.P("fixture.go:42:24 func-lit")
		o.s = x
	}}
	h.f(a)
}

func keepString(o *objString, a string) {rt.P("fixture.go:48:6 keepString")
	h := &holderString{f: func(x string) {rt.P("fixture.go:49:24 func-lit")
		o.s = x
	}}
	_ = h
}

func flow_string() {rt.P("fixture.go:55:6 flow_string")
	o := &objString{s: "c20", w: "c30"}
	runString(o, sourceString())
	sinkString(o.s)
}

func ctrl_string() {rt.P("fixture.go:61:6 ctrl_string")
	o := &objString{s: "c20", w: "c30"}
	keepString(o, sourceString())
	sinkString(o.s)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
