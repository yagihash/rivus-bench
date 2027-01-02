package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--conv-ptrs: for each type a flow function and two controls, each of which differs from it in one line.

type OInt struct{ a int }

type HInt struct{ p [2]*OInt }

type H2Int HInt

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	o := &OInt{a: 30}
	o2 := &OInt{a: 30}
	h := HInt{p: [2]*OInt{o, o2}}
	s, k := source(), 20
	_, _ = s, k
	g := H2Int(h)
	g.p[0].a = s
	sink(h.p[0].a)
}

func ctrl_int() {rt.P("fixture.go:24:6 ctrl_int")
	o := &OInt{a: 30}
	o2 := &OInt{a: 30}
	h := HInt{p: [2]*OInt{o, o2}}
	s, k := source(), 20
	_, _ = s, k
	g := H2Int(h)
	g.p[0].a = s
	sink(h.p[1].a)
}

func ctrl2_int() {rt.P("fixture.go:35:6 ctrl2_int")
	o := &OInt{a: 30}
	o2 := &OInt{a: 30}
	h := HInt{p: [2]*OInt{o, o2}}
	s, k := source(), 20
	_, _ = s, k
	g := H2Int(h)
	g.p[0].a = k
	sink(h.p[0].a)
}

type OString struct{ a string }

type HString struct{ p [2]*OString }

type H2String HString

func flow_string() {rt.P("fixture.go:52:6 flow_string")
	o := &OString{a: "c30"}
	o2 := &OString{a: "c30"}
	h := HString{p: [2]*OString{o, o2}}
	s, k := sourceString(), "c20"
	_, _ = s, k
	g := H2String(h)
	g.p[0].a = s
	sinkString(h.p[0].a)
}

func ctrl_string() {rt.P("fixture.go:63:6 ctrl_string")
	o := &OString{a: "c30"}
	o2 := &OString{a: "c30"}
	h := HString{p: [2]*OString{o, o2}}
	s, k := sourceString(), "c20"
	_, _ = s, k
	g := H2String(h)
	g.p[0].a = s
	sinkString(h.p[1].a)
}

func ctrl2_string() {rt.P("fixture.go:74:6 ctrl2_string")
	o := &OString{a: "c30"}
	o2 := &OString{a: "c30"}
	h := HString{p: [2]*OString{o, o2}}
	s, k := sourceString(), "c20"
	_, _ = s, k
	g := H2String(h)
	g.p[0].a = k
	sinkString(h.p[0].a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
