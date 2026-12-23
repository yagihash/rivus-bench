package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// closure--write-obj-arg: for each type a flow function and its control, which differs from it in one line.

type objInt struct{ s, w int }

func eachInt(a int, f func(int)) {rt.P("fixture.go:9:6 eachInt")
	f(a)
}

func runInt(o *objInt, a int) {rt.P("fixture.go:13:6 runInt")
	eachInt(a, func(x int) {rt.P("fixture.go:14:13 func-lit")
		o.s = x
	})
}

func flow_int() {rt.P("fixture.go:19:6 flow_int")
	o := &objInt{s: 20, w: 30}
	runInt(o, source())
	sink(o.s)
}

func ctrl_int() {rt.P("fixture.go:25:6 ctrl_int")
	o := &objInt{s: 20, w: 30}
	runInt(o, source())
	sink(o.w)
}

type objString struct{ s, w string }

func eachString(a string, f func(string)) {rt.P("fixture.go:33:6 eachString")
	f(a)
}

func runString(o *objString, a string) {rt.P("fixture.go:37:6 runString")
	eachString(a, func(x string) {rt.P("fixture.go:38:16 func-lit")
		o.s = x
	})
}

func flow_string() {rt.P("fixture.go:43:6 flow_string")
	o := &objString{s: "c20", w: "c30"}
	runString(o, sourceString())
	sinkString(o.s)
}

func ctrl_string() {rt.P("fixture.go:49:6 ctrl_string")
	o := &objString{s: "c20", w: "c30"}
	runString(o, sourceString())
	sinkString(o.w)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
