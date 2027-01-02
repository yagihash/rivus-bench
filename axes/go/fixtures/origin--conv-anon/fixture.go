package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--conv-anon: for each type a flow function and two controls, each of which differs from it in one line.

type OInt struct{ a int }

type HInt struct{ p *OInt }

type H2Int HInt

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	o := &OInt{a: 30}
	o2 := &OInt{a: 30}
	h := HInt{p: o}
	h2 := HInt{p: o2}
	s, k := source(), 20
	_, _, _, _ = h, h2, s, k
	g := struct{ p *OInt }(h)
	g.p.a = s
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:25:6 ctrl_int")
	o := &OInt{a: 30}
	o2 := &OInt{a: 30}
	h := HInt{p: o}
	h2 := HInt{p: o2}
	s, k := source(), 20
	_, _, _, _ = h, h2, s, k
	g := struct{ p *OInt }(h)
	g.p.a = s
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:37:6 ctrl2_int")
	o := &OInt{a: 30}
	o2 := &OInt{a: 30}
	h := HInt{p: o}
	h2 := HInt{p: o2}
	s, k := source(), 20
	_, _, _, _ = h, h2, s, k
	g := struct{ p *OInt }(h)
	g.p.a = k
	sink(o.a)
}

type OString struct{ a string }

type HString struct{ p *OString }

type H2String HString

func flow_string() {rt.P("fixture.go:55:6 flow_string")
	o := &OString{a: "c30"}
	o2 := &OString{a: "c30"}
	h := HString{p: o}
	h2 := HString{p: o2}
	s, k := sourceString(), "c20"
	_, _, _, _ = h, h2, s, k
	g := struct{ p *OString }(h)
	g.p.a = s
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:67:6 ctrl_string")
	o := &OString{a: "c30"}
	o2 := &OString{a: "c30"}
	h := HString{p: o}
	h2 := HString{p: o2}
	s, k := sourceString(), "c20"
	_, _, _, _ = h, h2, s, k
	g := struct{ p *OString }(h)
	g.p.a = s
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:79:6 ctrl2_string")
	o := &OString{a: "c30"}
	o2 := &OString{a: "c30"}
	h := HString{p: o}
	h2 := HString{p: o2}
	s, k := sourceString(), "c20"
	_, _, _, _ = h, h2, s, k
	g := struct{ p *OString }(h)
	g.p.a = k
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
