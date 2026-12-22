package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// alias--new-store-ret-check: for each type a flow function and its control, which differs from it in one line.

type objInt struct{ val int }

type holderInt struct{ o *objInt }

func buildInt(b *holderInt) *objInt {rt.P("fixture.go:11:6 buildInt")
	o := &objInt{val: 20}
	b.o = o
	return o
}

func checkInt(o *objInt) {rt.P("fixture.go:17:6 checkInt")
	sink(o.val)
}

func flow_int() {rt.P("fixture.go:21:6 flow_int")
	var b, c holderInt
	x := buildInt(&b)
	y := buildInt(&c)
	_, _ = x, y
	b.o.val = source()
	checkInt(x)
}

func ctrl_int() {rt.P("fixture.go:30:6 ctrl_int")
	var b, c holderInt
	x := buildInt(&b)
	y := buildInt(&c)
	_, _ = x, y
	b.o.val = source()
	checkInt(y)
}

type objString struct{ val string }

type holderString struct{ o *objString }

func buildString(b *holderString) *objString {rt.P("fixture.go:43:6 buildString")
	o := &objString{val: "c20"}
	b.o = o
	return o
}

func checkString(o *objString) {rt.P("fixture.go:49:6 checkString")
	sinkString(o.val)
}

func flow_string() {rt.P("fixture.go:53:6 flow_string")
	var b, c holderString
	x := buildString(&b)
	y := buildString(&c)
	_, _ = x, y
	b.o.val = sourceString()
	checkString(x)
}

func ctrl_string() {rt.P("fixture.go:62:6 ctrl_string")
	var b, c holderString
	x := buildString(&b)
	y := buildString(&c)
	_, _ = x, y
	b.o.val = sourceString()
	checkString(y)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
