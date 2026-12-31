package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--pair-list: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

type SInt struct {
	one *objInt
	all []*objInt
}

func mkInt() *SInt {rt.P("fixture.go:14:6 mkInt")
	x := &objInt{a: 30}
	return &SInt{one: x, all: []*objInt{{a: 30}, x}}
}

func flow_int() {rt.P("fixture.go:19:6 flow_int")
	q := mkInt()
	s, k := source(), 20
	_, _ = s, k
	q.all[1].a = s
	sink(q.one.a)
}

func ctrl_int() {rt.P("fixture.go:27:6 ctrl_int")
	q := mkInt()
	s, k := source(), 20
	_, _ = s, k
	q.all[0].a = s
	sink(q.one.a)
}

func ctrl2_int() {rt.P("fixture.go:35:6 ctrl2_int")
	q := mkInt()
	s, k := source(), 20
	_, _ = s, k
	q.all[1].a = k
	sink(q.one.a)
}

type objString struct{ a string }

type SString struct {
	one *objString
	all []*objString
}

func mkString() *SString {rt.P("fixture.go:50:6 mkString")
	x := &objString{a: "c30"}
	return &SString{one: x, all: []*objString{{a: "c30"}, x}}
}

func flow_string() {rt.P("fixture.go:55:6 flow_string")
	q := mkString()
	s, k := sourceString(), "c20"
	_, _ = s, k
	q.all[1].a = s
	sinkString(q.one.a)
}

func ctrl_string() {rt.P("fixture.go:63:6 ctrl_string")
	q := mkString()
	s, k := sourceString(), "c20"
	_, _ = s, k
	q.all[0].a = s
	sinkString(q.one.a)
}

func ctrl2_string() {rt.P("fixture.go:71:6 ctrl2_string")
	q := mkString()
	s, k := sourceString(), "c20"
	_, _ = s, k
	q.all[1].a = k
	sinkString(q.one.a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
