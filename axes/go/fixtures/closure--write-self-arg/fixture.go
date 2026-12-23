package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// closure--write-self-arg: for each type a flow function and its control, which differs from it in one line.

type objInt struct{ s, w int }

func eachInt(a int, f func(int)) {rt.P("fixture.go:9:6 eachInt")
	f(a)
}

func (o *objInt) run(a int) {rt.P("fixture.go:13:18 objInt.run")
	eachInt(a, func(x int) {rt.P("fixture.go:14:13 func-lit")
		o.s = x
	})
}

func flow_int() {rt.P("fixture.go:19:6 flow_int")
	o := &objInt{s: 20, w: 30}
	q := &objInt{s: 20, w: 30}
	o.run(source())
	q.run(20)
	sink(o.s)
}

func ctrl_int() {rt.P("fixture.go:27:6 ctrl_int")
	o := &objInt{s: 20, w: 30}
	q := &objInt{s: 20, w: 30}
	o.run(source())
	q.run(20)
	sink(q.s)
}

type objString struct{ s, w string }

func eachString(a string, f func(string)) {rt.P("fixture.go:37:6 eachString")
	f(a)
}

func (o *objString) run(a string) {rt.P("fixture.go:41:21 objString.run")
	eachString(a, func(x string) {rt.P("fixture.go:42:16 func-lit")
		o.s = x
	})
}

func flow_string() {rt.P("fixture.go:47:6 flow_string")
	o := &objString{s: "c20", w: "c30"}
	q := &objString{s: "c20", w: "c30"}
	o.run(sourceString())
	q.run("c20")
	sinkString(o.s)
}

func ctrl_string() {rt.P("fixture.go:55:6 ctrl_string")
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
