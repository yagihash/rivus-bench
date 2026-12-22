package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// alias--set-elem: for each type a flow function and its control, which differs from it in one line.

type objInt struct{ val int }

type holderInt struct{ os []*objInt }

func (b *holderInt) add(o *objInt) {rt.P("fixture.go:11:21 holderInt.add")
	b.os = append(b.os, o)
}

func flow_int() {rt.P("fixture.go:15:6 flow_int")
	o := &objInt{val: 20}
	p := &objInt{val: 30}
	_ = p
	var b holderInt
	b.add(o)
	b.os[0].val = source()
	sink(o.val)
}

func ctrl_int() {rt.P("fixture.go:25:6 ctrl_int")
	o := &objInt{val: 20}
	p := &objInt{val: 30}
	_ = p
	var b holderInt
	b.add(p)
	b.os[0].val = source()
	sink(o.val)
}

type objString struct{ val string }

type holderString struct{ os []*objString }

func (b *holderString) add(o *objString) {rt.P("fixture.go:39:24 holderString.add")
	b.os = append(b.os, o)
}

func flow_string() {rt.P("fixture.go:43:6 flow_string")
	o := &objString{val: "c20"}
	p := &objString{val: "c30"}
	_ = p
	var b holderString
	b.add(o)
	b.os[0].val = sourceString()
	sinkString(o.val)
}

func ctrl_string() {rt.P("fixture.go:53:6 ctrl_string")
	o := &objString{val: "c20"}
	p := &objString{val: "c30"}
	_ = p
	var b holderString
	b.add(p)
	b.os[0].val = sourceString()
	sinkString(o.val)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
