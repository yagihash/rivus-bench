package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// alias--set-nested: for each type a flow function and its control, which differs from it in one line.

type objInt struct{ val int }

type innerInt struct{ o *objInt }

type holderInt struct{ in innerInt }

func (b *holderInt) set(o *objInt) {rt.P("fixture.go:13:21 holderInt.set")
	b.in.o = o
}

func flow_int() {rt.P("fixture.go:17:6 flow_int")
	o := &objInt{val: 20}
	p := &objInt{val: 30}
	_ = p
	var b holderInt
	b.set(o)
	b.in.o.val = source()
	sink(o.val)
}

func ctrl_int() {rt.P("fixture.go:27:6 ctrl_int")
	o := &objInt{val: 20}
	p := &objInt{val: 30}
	_ = p
	var b holderInt
	b.set(p)
	b.in.o.val = source()
	sink(o.val)
}

type objString struct{ val string }

type innerString struct{ o *objString }

type holderString struct{ in innerString }

func (b *holderString) set(o *objString) {rt.P("fixture.go:43:24 holderString.set")
	b.in.o = o
}

func flow_string() {rt.P("fixture.go:47:6 flow_string")
	o := &objString{val: "c20"}
	p := &objString{val: "c30"}
	_ = p
	var b holderString
	b.set(o)
	b.in.o.val = sourceString()
	sinkString(o.val)
}

func ctrl_string() {rt.P("fixture.go:57:6 ctrl_string")
	o := &objString{val: "c20"}
	p := &objString{val: "c30"}
	_ = p
	var b holderString
	b.set(p)
	b.in.o.val = sourceString()
	sinkString(o.val)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
