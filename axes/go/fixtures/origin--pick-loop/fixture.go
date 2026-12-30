package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--pick-loop: for each type a flow function and two controls, each of which differs from it in one line.

type LInt struct {
	v    int
	next *LInt
}

func flow_int() {rt.P("fixture.go:12:6 flow_int")
	s, k := source(), 20
	_, _ = s, k
	last := &LInt{v: 30}
	head := &LInt{v: 30, next: &LInt{v: 30, next: last}}
	x := head
	for i := 0; i < 2; i++ {
		x = x.next
	}
	x.v = s
	sink(last.v)
}

func ctrl_int() {rt.P("fixture.go:25:6 ctrl_int")
	s, k := source(), 20
	_, _ = s, k
	last := &LInt{v: 30}
	head := &LInt{v: 30, next: &LInt{v: 30, next: last}}
	x := head
	for i := 0; i < 2; i++ {
		x = x.next
	}
	x.v = s
	sink(head.v)
}

func ctrl2_int() {rt.P("fixture.go:38:6 ctrl2_int")
	s, k := source(), 20
	_, _ = s, k
	last := &LInt{v: 30}
	head := &LInt{v: 30, next: &LInt{v: 30, next: last}}
	x := head
	for i := 0; i < 2; i++ {
		x = x.next
	}
	x.v = k
	sink(last.v)
}

type LString struct {
	v    string
	next *LString
}

func flow_string() {rt.P("fixture.go:56:6 flow_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	last := &LString{v: "c30"}
	head := &LString{v: "c30", next: &LString{v: "c30", next: last}}
	x := head
	for i := 0; i < 2; i++ {
		x = x.next
	}
	x.v = s
	sinkString(last.v)
}

func ctrl_string() {rt.P("fixture.go:69:6 ctrl_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	last := &LString{v: "c30"}
	head := &LString{v: "c30", next: &LString{v: "c30", next: last}}
	x := head
	for i := 0; i < 2; i++ {
		x = x.next
	}
	x.v = s
	sinkString(head.v)
}

func ctrl2_string() {rt.P("fixture.go:82:6 ctrl2_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	last := &LString{v: "c30"}
	head := &LString{v: "c30", next: &LString{v: "c30", next: last}}
	x := head
	for i := 0; i < 2; i++ {
		x = x.next
	}
	x.v = k
	sinkString(last.v)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
