package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// depth--rec-4: for each type a flow function and two controls, each of which differs from it in one line.

type ndInt struct {
	a, b int
	next *ndInt
}

func flow_int() {rt.P("fixture.go:12:6 flow_int")
	s, k := source(), 20
	n := &ndInt{next: &ndInt{next: &ndInt{next: &ndInt{}}}}
	n.next.next.next.a = s
	n.next.next.next.b = k
	sink(n.next.next.next.a)
}

func ctrl_int() {rt.P("fixture.go:20:6 ctrl_int")
	s, k := source(), 20
	n := &ndInt{next: &ndInt{next: &ndInt{next: &ndInt{}}}}
	n.next.next.next.a = s
	n.next.next.next.b = k
	sink(n.next.next.next.b)
}

func ctrl2_int() {rt.P("fixture.go:28:6 ctrl2_int")
	s, k := source(), 20
	n := &ndInt{next: &ndInt{next: &ndInt{next: &ndInt{}}}}
	n.next.next.next.a = s
	n.next.next.next.b = k
	sink(n.next.next.a)
}

type ndString struct {
	a, b string
	next *ndString
}

func flow_string() {rt.P("fixture.go:41:6 flow_string")
	s, k := sourceString(), "c20"
	n := &ndString{next: &ndString{next: &ndString{next: &ndString{}}}}
	n.next.next.next.a = s
	n.next.next.next.b = k
	sinkString(n.next.next.next.a)
}

func ctrl_string() {rt.P("fixture.go:49:6 ctrl_string")
	s, k := sourceString(), "c20"
	n := &ndString{next: &ndString{next: &ndString{next: &ndString{}}}}
	n.next.next.next.a = s
	n.next.next.next.b = k
	sinkString(n.next.next.next.b)
}

func ctrl2_string() {rt.P("fixture.go:57:6 ctrl2_string")
	s, k := sourceString(), "c20"
	n := &ndString{next: &ndString{next: &ndString{next: &ndString{}}}}
	n.next.next.next.a = s
	n.next.next.next.b = k
	sinkString(n.next.next.a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
