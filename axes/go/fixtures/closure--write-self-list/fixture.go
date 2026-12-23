package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// closure--write-self-list: for each type a flow function and its control, which differs from it in one line.

type objInt struct{ s, w int }

func (o *objInt) run(a int) {rt.P("fixture.go:9:18 objInt.run")
	fs := []func(int){func(x int) {rt.P("fixture.go:10:20 func-lit")
		o.s = x
	}}
	fs[0](a)
}

func flow_int() {rt.P("fixture.go:16:6 flow_int")
	o := &objInt{s: 20, w: 30}
	o.run(source())
	sink(o.s)
}

func ctrl_int() {rt.P("fixture.go:22:6 ctrl_int")
	o := &objInt{s: 20, w: 30}
	o.run(source())
	sink(o.w)
}

type objString struct{ s, w string }

func (o *objString) run(a string) {rt.P("fixture.go:30:21 objString.run")
	fs := []func(string){func(x string) {rt.P("fixture.go:31:23 func-lit")
		o.s = x
	}}
	fs[0](a)
}

func flow_string() {rt.P("fixture.go:37:6 flow_string")
	o := &objString{s: "c20", w: "c30"}
	o.run(sourceString())
	sinkString(o.s)
}

func ctrl_string() {rt.P("fixture.go:43:6 ctrl_string")
	o := &objString{s: "c20", w: "c30"}
	o.run(sourceString())
	sinkString(o.w)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
