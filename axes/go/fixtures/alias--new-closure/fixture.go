package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// alias--new-closure: for each type a flow function and its control, which differs from it in one line.

type objInt struct{ val int }

type holderInt struct{ f func(int) }

func registerInt(h *holderInt) *objInt {rt.P("fixture.go:11:6 registerInt")
	o := &objInt{val: 20}
	h.f = func(x int) {rt.P("fixture.go:13:8 func-lit")
		o.val = x
	}
	return o
}

func flow_int() {rt.P("fixture.go:19:6 flow_int")
	var h, k holderInt
	x := registerInt(&h)
	y := registerInt(&k)
	_, _ = x, y
	h.f(source())
	sink(x.val)
}

func ctrl_int() {rt.P("fixture.go:28:6 ctrl_int")
	var h, k holderInt
	x := registerInt(&h)
	y := registerInt(&k)
	_, _ = x, y
	h.f(source())
	sink(y.val)
}

type objString struct{ val string }

type holderString struct{ f func(string) }

func registerString(h *holderString) *objString {rt.P("fixture.go:41:6 registerString")
	o := &objString{val: "c20"}
	h.f = func(x string) {rt.P("fixture.go:43:8 func-lit")
		o.val = x
	}
	return o
}

func flow_string() {rt.P("fixture.go:49:6 flow_string")
	var h, k holderString
	x := registerString(&h)
	y := registerString(&k)
	_, _ = x, y
	h.f(sourceString())
	sinkString(x.val)
}

func ctrl_string() {rt.P("fixture.go:58:6 ctrl_string")
	var h, k holderString
	x := registerString(&h)
	y := registerString(&k)
	_, _ = x, y
	h.f(sourceString())
	sinkString(y.val)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
