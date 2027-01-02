package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--conv-map: for each type a flow function and two controls, each of which differs from it in one line.

type HInt struct{ m map[string]int }

type H2Int HInt

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	h := HInt{m: map[string]int{"a": 30}}
	h2 := HInt{m: map[string]int{"a": 30}}
	s, k := source(), 20
	_, _, _ = h2, s, k
	g := H2Int(h)
	g.m["a"] = s
	sink(h.m["a"])
}

func ctrl_int() {rt.P("fixture.go:21:6 ctrl_int")
	h := HInt{m: map[string]int{"a": 30}}
	h2 := HInt{m: map[string]int{"a": 30}}
	s, k := source(), 20
	_, _, _ = h2, s, k
	g := H2Int(h)
	g.m["a"] = s
	sink(h2.m["a"])
}

func ctrl2_int() {rt.P("fixture.go:31:6 ctrl2_int")
	h := HInt{m: map[string]int{"a": 30}}
	h2 := HInt{m: map[string]int{"a": 30}}
	s, k := source(), 20
	_, _, _ = h2, s, k
	g := H2Int(h)
	g.m["a"] = k
	sink(h.m["a"])
}

type HString struct{ m map[string]string }

type H2String HString

func flow_string() {rt.P("fixture.go:45:6 flow_string")
	h := HString{m: map[string]string{"a": "c30"}}
	h2 := HString{m: map[string]string{"a": "c30"}}
	s, k := sourceString(), "c20"
	_, _, _ = h2, s, k
	g := H2String(h)
	g.m["a"] = s
	sinkString(h.m["a"])
}

func ctrl_string() {rt.P("fixture.go:55:6 ctrl_string")
	h := HString{m: map[string]string{"a": "c30"}}
	h2 := HString{m: map[string]string{"a": "c30"}}
	s, k := sourceString(), "c20"
	_, _, _ = h2, s, k
	g := H2String(h)
	g.m["a"] = s
	sinkString(h2.m["a"])
}

func ctrl2_string() {rt.P("fixture.go:65:6 ctrl2_string")
	h := HString{m: map[string]string{"a": "c30"}}
	h2 := HString{m: map[string]string{"a": "c30"}}
	s, k := sourceString(), "c20"
	_, _, _ = h2, s, k
	g := H2String(h)
	g.m["a"] = k
	sinkString(h.m["a"])
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
