package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// closure--write-obj-list: for each type a flow function and its control, which differs from it in one line.

type objInt struct{ s, w int }

func runInt(o *objInt, a int) {rt.P("fixture.go:9:6 runInt")
	fs := []func(int){func(x int) {rt.P("fixture.go:10:20 func-lit")
		o.s = x
	}}
	fs[0](a)
}

func flow_int() {rt.P("fixture.go:16:6 flow_int")
	o := &objInt{s: 20, w: 30}
	q := &objInt{s: 20, w: 30}
	runInt(o, source())
	runInt(q, 20)
	sink(o.s)
}

func ctrl_int() {rt.P("fixture.go:24:6 ctrl_int")
	o := &objInt{s: 20, w: 30}
	q := &objInt{s: 20, w: 30}
	runInt(o, source())
	runInt(q, 20)
	sink(q.s)
}

type objString struct{ s, w string }

func runString(o *objString, a string) {rt.P("fixture.go:34:6 runString")
	fs := []func(string){func(x string) {rt.P("fixture.go:35:23 func-lit")
		o.s = x
	}}
	fs[0](a)
}

func flow_string() {rt.P("fixture.go:41:6 flow_string")
	o := &objString{s: "c20", w: "c30"}
	q := &objString{s: "c20", w: "c30"}
	runString(o, sourceString())
	runString(q, "c20")
	sinkString(o.s)
}

func ctrl_string() {rt.P("fixture.go:49:6 ctrl_string")
	o := &objString{s: "c20", w: "c30"}
	q := &objString{s: "c20", w: "c30"}
	runString(o, sourceString())
	runString(q, "c20")
	sinkString(q.s)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
