package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// closure--write-obj-ret: for each type a flow function and its control, which differs from it in one line.

type objInt struct{ s, w int }

func setterInt(o *objInt) func(int) {rt.P("fixture.go:9:6 setterInt")
	return func(x int) {rt.P("fixture.go:10:9 func-lit")
		o.s = x
	}
}

func flow_int() {rt.P("fixture.go:15:6 flow_int")
	o := &objInt{s: 20, w: 30}
	q := &objInt{s: 20, w: 30}
	f := setterInt(o)
	g := setterInt(q)
	f(source())
	g(20)
	sink(o.s)
}

func ctrl_int() {rt.P("fixture.go:25:6 ctrl_int")
	o := &objInt{s: 20, w: 30}
	q := &objInt{s: 20, w: 30}
	f := setterInt(o)
	g := setterInt(q)
	f(source())
	g(20)
	sink(q.s)
}

type objString struct{ s, w string }

func setterString(o *objString) func(string) {rt.P("fixture.go:37:6 setterString")
	return func(x string) {rt.P("fixture.go:38:9 func-lit")
		o.s = x
	}
}

func flow_string() {rt.P("fixture.go:43:6 flow_string")
	o := &objString{s: "c20", w: "c30"}
	q := &objString{s: "c20", w: "c30"}
	f := setterString(o)
	g := setterString(q)
	f(sourceString())
	g("c20")
	sinkString(o.s)
}

func ctrl_string() {rt.P("fixture.go:53:6 ctrl_string")
	o := &objString{s: "c20", w: "c30"}
	q := &objString{s: "c20", w: "c30"}
	f := setterString(o)
	g := setterString(q)
	f(sourceString())
	g("c20")
	sinkString(q.s)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
