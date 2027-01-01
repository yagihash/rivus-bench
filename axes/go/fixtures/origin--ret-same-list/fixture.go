package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--ret-same-list: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

func mkInt() (*objInt, []*objInt) {rt.P("fixture.go:9:6 mkInt")
	x := &objInt{a: 30}
	return x, []*objInt{x}
}

func flow_int() {rt.P("fixture.go:14:6 flow_int")
	o, l := mkInt()
	o2, l2 := mkInt()
	s, k := source(), 20
	_, _, _, _, _, _ = o, l, o2, l2, s, k
	l[0].a = s
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:23:6 ctrl_int")
	o, l := mkInt()
	o2, l2 := mkInt()
	s, k := source(), 20
	_, _, _, _, _, _ = o, l, o2, l2, s, k
	l[0].a = s
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:32:6 ctrl2_int")
	o, l := mkInt()
	o2, l2 := mkInt()
	s, k := source(), 20
	_, _, _, _, _, _ = o, l, o2, l2, s, k
	l[0].a = k
	sink(o.a)
}

type objString struct{ a string }

func mkString() (*objString, []*objString) {rt.P("fixture.go:43:6 mkString")
	x := &objString{a: "c30"}
	return x, []*objString{x}
}

func flow_string() {rt.P("fixture.go:48:6 flow_string")
	o, l := mkString()
	o2, l2 := mkString()
	s, k := sourceString(), "c20"
	_, _, _, _, _, _ = o, l, o2, l2, s, k
	l[0].a = s
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:57:6 ctrl_string")
	o, l := mkString()
	o2, l2 := mkString()
	s, k := sourceString(), "c20"
	_, _, _, _, _, _ = o, l, o2, l2, s, k
	l[0].a = s
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:66:6 ctrl2_string")
	o, l := mkString()
	o2, l2 := mkString()
	s, k := sourceString(), "c20"
	_, _, _, _, _, _ = o, l, o2, l2, s, k
	l[0].a = k
	sinkString(o.a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
