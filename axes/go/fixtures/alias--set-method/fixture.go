package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// alias--set-method: for each type a flow function and its control, which differs from it in one line.

type objInt struct{ val int }

type holderInt struct{ o *objInt }

func (b *holderInt) set(o *objInt) {rt.P("fixture.go:11:21 holderInt.set")
	b.o = o
}

func (b *holderInt) write(v int) {rt.P("fixture.go:15:21 holderInt.write")
	b.o.val = v
}

func flow_int() {rt.P("fixture.go:19:6 flow_int")
	o := &objInt{val: 20}
	p := &objInt{val: 30}
	_ = p
	var b holderInt
	b.set(o)
	b.write(source())
	sink(o.val)
}

func ctrl_int() {rt.P("fixture.go:29:6 ctrl_int")
	o := &objInt{val: 20}
	p := &objInt{val: 30}
	_ = p
	var b holderInt
	b.set(p)
	b.write(source())
	sink(o.val)
}

type objString struct{ val string }

type holderString struct{ o *objString }

func (b *holderString) set(o *objString) {rt.P("fixture.go:43:24 holderString.set")
	b.o = o
}

func (b *holderString) write(v string) {rt.P("fixture.go:47:24 holderString.write")
	b.o.val = v
}

func flow_string() {rt.P("fixture.go:51:6 flow_string")
	o := &objString{val: "c20"}
	p := &objString{val: "c30"}
	_ = p
	var b holderString
	b.set(o)
	b.write(sourceString())
	sinkString(o.val)
}

func ctrl_string() {rt.P("fixture.go:61:6 ctrl_string")
	o := &objString{val: "c20"}
	p := &objString{val: "c30"}
	_ = p
	var b holderString
	b.set(p)
	b.write(sourceString())
	sinkString(o.val)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
