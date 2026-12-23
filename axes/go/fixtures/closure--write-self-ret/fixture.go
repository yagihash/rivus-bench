package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// closure--write-self-ret: for each type a flow function and its control, which differs from it in one line.

type objInt struct{ s, w int }

func (o *objInt) setter() func(int) {rt.P("fixture.go:9:18 objInt.setter")
	return func(x int) {rt.P("fixture.go:10:9 func-lit")
		o.s = x
	}
}

func (o *objInt) run(a int) {rt.P("fixture.go:15:18 objInt.run")
	f := o.setter()
	f(a)
}

func (o *objInt) keep(a int) {rt.P("fixture.go:20:18 objInt.keep")
	_ = o.setter()
}

func flow_int() {rt.P("fixture.go:24:6 flow_int")
	o := &objInt{s: 20, w: 30}
	o.run(source())
	sink(o.s)
}

func ctrl_int() {rt.P("fixture.go:30:6 ctrl_int")
	o := &objInt{s: 20, w: 30}
	o.keep(source())
	sink(o.s)
}

type objString struct{ s, w string }

func (o *objString) setter() func(string) {rt.P("fixture.go:38:21 objString.setter")
	return func(x string) {rt.P("fixture.go:39:9 func-lit")
		o.s = x
	}
}

func (o *objString) run(a string) {rt.P("fixture.go:44:21 objString.run")
	f := o.setter()
	f(a)
}

func (o *objString) keep(a string) {rt.P("fixture.go:49:21 objString.keep")
	_ = o.setter()
}

func flow_string() {rt.P("fixture.go:53:6 flow_string")
	o := &objString{s: "c20", w: "c30"}
	o.run(sourceString())
	sinkString(o.s)
}

func ctrl_string() {rt.P("fixture.go:59:6 ctrl_string")
	o := &objString{s: "c20", w: "c30"}
	o.keep(sourceString())
	sinkString(o.s)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
