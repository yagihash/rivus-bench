package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// alias--set-narrowed: for each type a flow function and its control, which differs from it in one line.

type objInt struct{ val, rest int }

func markInt[E any](x E, v int) {rt.P("fixture.go:9:6 markInt")
	if b, ok := any(x).(*objInt); ok {
		b.val = v
	}
}

func flow_int() {rt.P("fixture.go:15:6 flow_int")
	a := &objInt{val: 20, rest: 30}
	markInt(a, source())
	sink(a.val)
}

func ctrl_int() {rt.P("fixture.go:21:6 ctrl_int")
	a := &objInt{val: 20, rest: 30}
	markInt(a, source())
	sink(a.rest)
}

type objString struct{ val, rest string }

func markString[E any](x E, v string) {rt.P("fixture.go:29:6 markString")
	if b, ok := any(x).(*objString); ok {
		b.val = v
	}
}

func flow_string() {rt.P("fixture.go:35:6 flow_string")
	a := &objString{val: "c20", rest: "c30"}
	markString(a, sourceString())
	sinkString(a.val)
}

func ctrl_string() {rt.P("fixture.go:41:6 ctrl_string")
	a := &objString{val: "c20", rest: "c30"}
	markString(a, sourceString())
	sinkString(a.rest)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
