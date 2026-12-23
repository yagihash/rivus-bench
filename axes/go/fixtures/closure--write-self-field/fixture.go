package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// closure--write-self-field: for each type a flow function and its control, which differs from it in one line.

type objInt struct{ s, w int }

type holderInt struct{ f func(int) }

func (o *objInt) run(a int) {rt.P("fixture.go:11:18 objInt.run")
	h := &holderInt{f: func(x int) {rt.P("fixture.go:12:21 func-lit")
		o.s = x
	}}
	h.f(a)
}

func flow_int() {rt.P("fixture.go:18:6 flow_int")
	o := &objInt{s: 20, w: 30}
	q := &objInt{s: 20, w: 30}
	o.run(source())
	q.run(20)
	sink(o.s)
}

func ctrl_int() {rt.P("fixture.go:26:6 ctrl_int")
	o := &objInt{s: 20, w: 30}
	q := &objInt{s: 20, w: 30}
	o.run(source())
	q.run(20)
	sink(q.s)
}

type objString struct{ s, w string }

type holderString struct{ f func(string) }

func (o *objString) run(a string) {rt.P("fixture.go:38:21 objString.run")
	h := &holderString{f: func(x string) {rt.P("fixture.go:39:24 func-lit")
		o.s = x
	}}
	h.f(a)
}

func flow_string() {rt.P("fixture.go:45:6 flow_string")
	o := &objString{s: "c20", w: "c30"}
	q := &objString{s: "c20", w: "c30"}
	o.run(sourceString())
	q.run("c20")
	sinkString(o.s)
}

func ctrl_string() {rt.P("fixture.go:53:6 ctrl_string")
	o := &objString{s: "c20", w: "c30"}
	q := &objString{s: "c20", w: "c30"}
	o.run(sourceString())
	q.run("c20")
	sinkString(q.s)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
