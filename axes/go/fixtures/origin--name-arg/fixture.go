package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--name-arg: for each type a flow function and two controls, each of which differs from it in one line.

type OInt struct{ a int }

type DInt struct{ p *OInt }

func putInt(o *OInt, s int) {rt.P("fixture.go:11:6 putInt")
	o.a = s
}

func flow_int() {rt.P("fixture.go:15:6 flow_int")
	h := &DInt{p: &OInt{a: 30}}
	h2 := &DInt{p: &OInt{a: 30}}
	k := h
	s, c := source(), 20
	_, _, _, _ = h2, k, s, c
	putInt(h.p, s)
	sink(k.p.a)
}

func ctrl_int() {rt.P("fixture.go:25:6 ctrl_int")
	h := &DInt{p: &OInt{a: 30}}
	h2 := &DInt{p: &OInt{a: 30}}
	k := h
	s, c := source(), 20
	_, _, _, _ = h2, k, s, c
	putInt(h.p, s)
	sink(h2.p.a)
}

func ctrl2_int() {rt.P("fixture.go:35:6 ctrl2_int")
	h := &DInt{p: &OInt{a: 30}}
	h2 := &DInt{p: &OInt{a: 30}}
	k := h
	s, c := source(), 20
	_, _, _, _ = h2, k, s, c
	putInt(h.p, c)
	sink(k.p.a)
}

type OString struct{ a string }

type DString struct{ p *OString }

func putString(o *OString, s string) {rt.P("fixture.go:49:6 putString")
	o.a = s
}

func flow_string() {rt.P("fixture.go:53:6 flow_string")
	h := &DString{p: &OString{a: "c30"}}
	h2 := &DString{p: &OString{a: "c30"}}
	k := h
	s, c := sourceString(), "c20"
	_, _, _, _ = h2, k, s, c
	putString(h.p, s)
	sinkString(k.p.a)
}

func ctrl_string() {rt.P("fixture.go:63:6 ctrl_string")
	h := &DString{p: &OString{a: "c30"}}
	h2 := &DString{p: &OString{a: "c30"}}
	k := h
	s, c := sourceString(), "c20"
	_, _, _, _ = h2, k, s, c
	putString(h.p, s)
	sinkString(h2.p.a)
}

func ctrl2_string() {rt.P("fixture.go:73:6 ctrl2_string")
	h := &DString{p: &OString{a: "c30"}}
	h2 := &DString{p: &OString{a: "c30"}}
	k := h
	s, c := sourceString(), "c20"
	_, _, _, _ = h2, k, s, c
	putString(h.p, c)
	sinkString(k.p.a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
