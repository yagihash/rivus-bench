package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--range-val: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

func flow_int() {rt.P("fixture.go:9:6 flow_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	m := map[string]*objInt{"a": o}
	for _, x := range m {
		x.a = s
	}
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:21:6 ctrl_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	m := map[string]*objInt{"a": o}
	for _, x := range m {
		x.a = s
	}
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:33:6 ctrl2_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	m := map[string]*objInt{"a": o}
	for _, x := range m {
		x.a = k
	}
	sink(o.a)
}

type objString struct{ a string }

func flow_string() {rt.P("fixture.go:47:6 flow_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	m := map[string]*objString{"a": o}
	for _, x := range m {
		x.a = s
	}
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:59:6 ctrl_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	m := map[string]*objString{"a": o}
	for _, x := range m {
		x.a = s
	}
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:71:6 ctrl2_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	m := map[string]*objString{"a": o}
	for _, x := range m {
		x.a = k
	}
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
