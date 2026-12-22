package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// alias--new-closure-check: for each type a flow function and its control, which differs from it in one line.

type objInt struct{ val int }

type holderInt struct{ f func(int) }

func registerInt(h *holderInt) *objInt {rt.P("fixture.go:11:6 registerInt")
	o := &objInt{val: 20}
	h.f = func(x int) {rt.P("fixture.go:13:8 func-lit")
		o.val = x
	}
	return o
}

func checkInt(o *objInt) {rt.P("fixture.go:19:6 checkInt")
	sink(o.val)
}

func flow_int() {rt.P("fixture.go:23:6 flow_int")
	var h, k holderInt
	x := registerInt(&h)
	y := registerInt(&k)
	_, _ = x, y
	h.f(source())
	checkInt(x)
}

func ctrl_int() {rt.P("fixture.go:32:6 ctrl_int")
	var h, k holderInt
	x := registerInt(&h)
	y := registerInt(&k)
	_, _ = x, y
	h.f(source())
	checkInt(y)
}

type objString struct{ val string }

type holderString struct{ f func(string) }

func registerString(h *holderString) *objString {rt.P("fixture.go:45:6 registerString")
	o := &objString{val: "c20"}
	h.f = func(x string) {rt.P("fixture.go:47:8 func-lit")
		o.val = x
	}
	return o
}

func checkString(o *objString) {rt.P("fixture.go:53:6 checkString")
	sinkString(o.val)
}

func flow_string() {rt.P("fixture.go:57:6 flow_string")
	var h, k holderString
	x := registerString(&h)
	y := registerString(&k)
	_, _ = x, y
	h.f(sourceString())
	checkString(x)
}

func ctrl_string() {rt.P("fixture.go:66:6 ctrl_string")
	var h, k holderString
	x := registerString(&h)
	y := registerString(&k)
	_, _ = x, y
	h.f(sourceString())
	checkString(y)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
