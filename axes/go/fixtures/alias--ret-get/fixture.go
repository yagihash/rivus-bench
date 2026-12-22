package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// alias--ret-get: for each type a flow function and its control, which differs from it in one line.

type objInt struct{ val int }

type holderInt struct{ o *objInt }

func (b *holderInt) get() *objInt {rt.P("fixture.go:11:21 holderInt.get")
	return b.o
}

func (b *holderInt) snapshot() *objInt {rt.P("fixture.go:15:21 holderInt.snapshot")
	c := *b.o
	return &c
}

func flow_int() {rt.P("fixture.go:20:6 flow_int")
	b := &holderInt{o: &objInt{val: 20}}
	q := b.get()
	q.val = source()
	sink(b.o.val)
}

func ctrl_int() {rt.P("fixture.go:27:6 ctrl_int")
	b := &holderInt{o: &objInt{val: 20}}
	q := b.snapshot()
	q.val = source()
	sink(b.o.val)
}

type objString struct{ val string }

type holderString struct{ o *objString }

func (b *holderString) get() *objString {rt.P("fixture.go:38:24 holderString.get")
	return b.o
}

func (b *holderString) snapshot() *objString {rt.P("fixture.go:42:24 holderString.snapshot")
	c := *b.o
	return &c
}

func flow_string() {rt.P("fixture.go:47:6 flow_string")
	b := &holderString{o: &objString{val: "c20"}}
	q := b.get()
	q.val = sourceString()
	sinkString(b.o.val)
}

func ctrl_string() {rt.P("fixture.go:54:6 ctrl_string")
	b := &holderString{o: &objString{val: "c20"}}
	q := b.snapshot()
	q.val = sourceString()
	sinkString(b.o.val)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
