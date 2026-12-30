package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--pick-index: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

type GInt struct{ p *objInt }

type NInt struct{ h GInt }

func setInt(o *objInt, v int) {rt.P("fixture.go:13:6 setInt")
	o.a = v
}

func flow_int() {rt.P("fixture.go:17:6 flow_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	ns := []NInt{{GInt{o}}, {GInt{o2}}}
	setInt(ns[0].h.p, s)
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:27:6 ctrl_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	ns := []NInt{{GInt{o}}, {GInt{o2}}}
	setInt(ns[0].h.p, s)
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:37:6 ctrl2_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	ns := []NInt{{GInt{o}}, {GInt{o2}}}
	setInt(ns[0].h.p, k)
	sink(o.a)
}

type objString struct{ a string }

type GString struct{ p *objString }

type NString struct{ h GString }

func setString(o *objString, v string) {rt.P("fixture.go:53:6 setString")
	o.a = v
}

func flow_string() {rt.P("fixture.go:57:6 flow_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	ns := []NString{{GString{o}}, {GString{o2}}}
	setString(ns[0].h.p, s)
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:67:6 ctrl_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	ns := []NString{{GString{o}}, {GString{o2}}}
	setString(ns[0].h.p, s)
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:77:6 ctrl2_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	ns := []NString{{GString{o}}, {GString{o2}}}
	setString(ns[0].h.p, k)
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
