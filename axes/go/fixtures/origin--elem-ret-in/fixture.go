package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--elem-ret-in: for each type a flow function and two controls, each of which differs from it in one line.

type LeafInt struct{ v int }

type BoxInt struct{ in LeafInt }

func fInt(q []*BoxInt) *LeafInt {rt.P("fixture.go:11:6 fInt")
	return &q[0].in
}

func flow_int() {rt.P("fixture.go:15:6 flow_int")
	o := &BoxInt{in: LeafInt{v: 30}}
	o2 := &BoxInt{in: LeafInt{v: 30}}
	m := []*BoxInt{o, o2}
	s, k := source(), 20
	_, _ = s, k
	fInt(m).v = s
	sink(o.in.v)
}

func ctrl_int() {rt.P("fixture.go:25:6 ctrl_int")
	o := &BoxInt{in: LeafInt{v: 30}}
	o2 := &BoxInt{in: LeafInt{v: 30}}
	m := []*BoxInt{o, o2}
	s, k := source(), 20
	_, _ = s, k
	fInt(m).v = s
	sink(o2.in.v)
}

func ctrl2_int() {rt.P("fixture.go:35:6 ctrl2_int")
	o := &BoxInt{in: LeafInt{v: 30}}
	o2 := &BoxInt{in: LeafInt{v: 30}}
	m := []*BoxInt{o, o2}
	s, k := source(), 20
	_, _ = s, k
	fInt(m).v = k
	sink(o.in.v)
}

type LeafString struct{ v string }

type BoxString struct{ in LeafString }

func fString(q []*BoxString) *LeafString {rt.P("fixture.go:49:6 fString")
	return &q[0].in
}

func flow_string() {rt.P("fixture.go:53:6 flow_string")
	o := &BoxString{in: LeafString{v: "c30"}}
	o2 := &BoxString{in: LeafString{v: "c30"}}
	m := []*BoxString{o, o2}
	s, k := sourceString(), "c20"
	_, _ = s, k
	fString(m).v = s
	sinkString(o.in.v)
}

func ctrl_string() {rt.P("fixture.go:63:6 ctrl_string")
	o := &BoxString{in: LeafString{v: "c30"}}
	o2 := &BoxString{in: LeafString{v: "c30"}}
	m := []*BoxString{o, o2}
	s, k := sourceString(), "c20"
	_, _ = s, k
	fString(m).v = s
	sinkString(o2.in.v)
}

func ctrl2_string() {rt.P("fixture.go:73:6 ctrl2_string")
	o := &BoxString{in: LeafString{v: "c30"}}
	o2 := &BoxString{in: LeafString{v: "c30"}}
	m := []*BoxString{o, o2}
	s, k := sourceString(), "c20"
	_, _ = s, k
	fString(m).v = k
	sinkString(o.in.v)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
