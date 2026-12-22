package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// alias--set-replace: for each type a flow function and its control, which differs from it in one line.

type objInt struct{ val int }

type holderInt struct{ o *objInt }

func (b *holderInt) set(o *objInt) {rt.P("fixture.go:11:21 holderInt.set")
	b.o = o
}

func flow_int() {rt.P("fixture.go:15:6 flow_int")
	o := &objInt{val: 20}
	p := &objInt{val: 30}
	var b holderInt
	b.set(o)
	b.set(p)
	b.o.val = source()
	sink(p.val)
}

func ctrl_int() {rt.P("fixture.go:25:6 ctrl_int")
	o := &objInt{val: 20}
	p := &objInt{val: 30}
	var b holderInt
	b.set(o)
	b.set(p)
	b.o.val = source()
	sink(o.val)
}

type objString struct{ val string }

type holderString struct{ o *objString }

func (b *holderString) set(o *objString) {rt.P("fixture.go:39:24 holderString.set")
	b.o = o
}

func flow_string() {rt.P("fixture.go:43:6 flow_string")
	o := &objString{val: "c20"}
	p := &objString{val: "c30"}
	var b holderString
	b.set(o)
	b.set(p)
	b.o.val = sourceString()
	sinkString(p.val)
}

func ctrl_string() {rt.P("fixture.go:53:6 ctrl_string")
	o := &objString{val: "c20"}
	p := &objString{val: "c30"}
	var b holderString
	b.set(o)
	b.set(p)
	b.o.val = sourceString()
	sinkString(o.val)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
