package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// alias--new-two-res: for each type a flow function and its control, which differs from it in one line.

type objInt struct{ val int }

func twiceInt() (*objInt, *objInt) {rt.P("fixture.go:9:6 twiceInt")
	o := &objInt{val: 20}
	return o, o
}

func flow_int() {rt.P("fixture.go:14:6 flow_int")
	a, b := twiceInt()
	c, d := twiceInt()
	_, _, _ = b, c, d
	a.val = source()
	sink(b.val)
}

func ctrl_int() {rt.P("fixture.go:22:6 ctrl_int")
	a, b := twiceInt()
	c, d := twiceInt()
	_, _, _ = b, c, d
	a.val = source()
	sink(d.val)
}

type objString struct{ val string }

func twiceString() (*objString, *objString) {rt.P("fixture.go:32:6 twiceString")
	o := &objString{val: "c20"}
	return o, o
}

func flow_string() {rt.P("fixture.go:37:6 flow_string")
	a, b := twiceString()
	c, d := twiceString()
	_, _, _ = b, c, d
	a.val = sourceString()
	sinkString(b.val)
}

func ctrl_string() {rt.P("fixture.go:45:6 ctrl_string")
	a, b := twiceString()
	c, d := twiceString()
	_, _, _ = b, c, d
	a.val = sourceString()
	sinkString(d.val)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
