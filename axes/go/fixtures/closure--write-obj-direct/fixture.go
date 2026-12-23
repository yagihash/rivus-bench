package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// closure--write-obj-direct: for each type a flow function and its control, which differs from it in one line.

type objInt struct{ s, w int }

func runInt(o *objInt, a int) {rt.P("fixture.go:9:6 runInt")
	f := func(x int) {rt.P("fixture.go:10:7 func-lit")
		o.s = x
	}
	f(a)
}

func keepInt(o *objInt, a int) {rt.P("fixture.go:16:6 keepInt")
	f := func(x int) {rt.P("fixture.go:17:7 func-lit")
		o.s = x
	}
	_ = f
}

func flow_int() {rt.P("fixture.go:23:6 flow_int")
	o := &objInt{s: 20, w: 30}
	runInt(o, source())
	sink(o.s)
}

func ctrl_int() {rt.P("fixture.go:29:6 ctrl_int")
	o := &objInt{s: 20, w: 30}
	keepInt(o, source())
	sink(o.s)
}

type objString struct{ s, w string }

func runString(o *objString, a string) {rt.P("fixture.go:37:6 runString")
	f := func(x string) {rt.P("fixture.go:38:7 func-lit")
		o.s = x
	}
	f(a)
}

func keepString(o *objString, a string) {rt.P("fixture.go:44:6 keepString")
	f := func(x string) {rt.P("fixture.go:45:7 func-lit")
		o.s = x
	}
	_ = f
}

func flow_string() {rt.P("fixture.go:51:6 flow_string")
	o := &objString{s: "c20", w: "c30"}
	runString(o, sourceString())
	sinkString(o.s)
}

func ctrl_string() {rt.P("fixture.go:57:6 ctrl_string")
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
