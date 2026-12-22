package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// alias--new-two-args: for each type a flow function and its control, which differs from it in one line.

type objInt struct{ val int }

type holderInt struct{ o *objInt }

func linkInt(a, b *holderInt) {rt.P("fixture.go:11:6 linkInt")
	o := &objInt{val: 20}
	a.o = o
	b.o = o
}

func flow_int() {rt.P("fixture.go:17:6 flow_int")
	var a, b, c, d holderInt
	linkInt(&a, &b)
	linkInt(&c, &d)
	a.o.val = source()
	sink(b.o.val)
}

func ctrl_int() {rt.P("fixture.go:25:6 ctrl_int")
	var a, b, c, d holderInt
	linkInt(&a, &b)
	linkInt(&c, &d)
	a.o.val = source()
	sink(d.o.val)
}

type objString struct{ val string }

type holderString struct{ o *objString }

func linkString(a, b *holderString) {rt.P("fixture.go:37:6 linkString")
	o := &objString{val: "c20"}
	a.o = o
	b.o = o
}

func flow_string() {rt.P("fixture.go:43:6 flow_string")
	var a, b, c, d holderString
	linkString(&a, &b)
	linkString(&c, &d)
	a.o.val = sourceString()
	sinkString(b.o.val)
}

func ctrl_string() {rt.P("fixture.go:51:6 ctrl_string")
	var a, b, c, d holderString
	linkString(&a, &b)
	linkString(&c, &d)
	a.o.val = sourceString()
	sinkString(d.o.val)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
