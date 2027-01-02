package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--conv-arg: for each type a flow function and two controls, each of which differs from it in one line.

type OInt struct{ a int }

type HInt struct{ p *OInt }

type H2Int HInt

func wInt(g H2Int, v int) {rt.P("fixture.go:13:6 wInt")
	g.p.a = v
}

func flow_int() {rt.P("fixture.go:17:6 flow_int")
	o := &OInt{a: 30}
	o2 := &OInt{a: 30}
	h := HInt{p: o}
	h2 := HInt{p: o2}
	s, k := source(), 20
	_, _, _, _ = h, h2, s, k
	wInt(H2Int(h), s)
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:28:6 ctrl_int")
	o := &OInt{a: 30}
	o2 := &OInt{a: 30}
	h := HInt{p: o}
	h2 := HInt{p: o2}
	s, k := source(), 20
	_, _, _, _ = h, h2, s, k
	wInt(H2Int(h), s)
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:39:6 ctrl2_int")
	o := &OInt{a: 30}
	o2 := &OInt{a: 30}
	h := HInt{p: o}
	h2 := HInt{p: o2}
	s, k := source(), 20
	_, _, _, _ = h, h2, s, k
	wInt(H2Int(h), k)
	sink(o.a)
}

type OString struct{ a string }

type HString struct{ p *OString }

type H2String HString

func wString(g H2String, v string) {rt.P("fixture.go:56:6 wString")
	g.p.a = v
}

func flow_string() {rt.P("fixture.go:60:6 flow_string")
	o := &OString{a: "c30"}
	o2 := &OString{a: "c30"}
	h := HString{p: o}
	h2 := HString{p: o2}
	s, k := sourceString(), "c20"
	_, _, _, _ = h, h2, s, k
	wString(H2String(h), s)
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:71:6 ctrl_string")
	o := &OString{a: "c30"}
	o2 := &OString{a: "c30"}
	h := HString{p: o}
	h2 := HString{p: o2}
	s, k := sourceString(), "c20"
	_, _, _, _ = h, h2, s, k
	wString(H2String(h), s)
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:82:6 ctrl2_string")
	o := &OString{a: "c30"}
	o2 := &OString{a: "c30"}
	h := HString{p: o}
	h2 := HString{p: o2}
	s, k := sourceString(), "c20"
	_, _, _, _ = h, h2, s, k
	wString(H2String(h), k)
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
