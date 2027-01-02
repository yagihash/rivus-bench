package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--conv-val: for each type a flow function and two controls, each of which differs from it in one line.

type HInt struct{ n int }

type H2Int HInt

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	h := HInt{n: 30}
	s, k := source(), 20
	_, _ = s, k
	g := H2Int(h)
	g.n = s
	sink(g.n)
}

func ctrl_int() {rt.P("fixture.go:20:6 ctrl_int")
	h := HInt{n: 30}
	s, k := source(), 20
	_, _ = s, k
	g := H2Int(h)
	g.n = s
	sink(h.n)
}

func ctrl2_int() {rt.P("fixture.go:29:6 ctrl2_int")
	h := HInt{n: 30}
	s, k := source(), 20
	_, _ = s, k
	g := H2Int(h)
	g.n = k
	sink(g.n)
}

type HString struct{ n string }

type H2String HString

func flow_string() {rt.P("fixture.go:42:6 flow_string")
	h := HString{n: "c30"}
	s, k := sourceString(), "c20"
	_, _ = s, k
	g := H2String(h)
	g.n = s
	sinkString(g.n)
}

func ctrl_string() {rt.P("fixture.go:51:6 ctrl_string")
	h := HString{n: "c30"}
	s, k := sourceString(), "c20"
	_, _ = s, k
	g := H2String(h)
	g.n = s
	sinkString(h.n)
}

func ctrl2_string() {rt.P("fixture.go:60:6 ctrl2_string")
	h := HString{n: "c30"}
	s, k := sourceString(), "c20"
	_, _ = s, k
	g := H2String(h)
	g.n = k
	sinkString(g.n)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
