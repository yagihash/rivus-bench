package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--repack-elem: for each type a flow function and two controls, each of which differs from it in one line.

type PInt struct{ b int }

type QInt struct{ p *PInt }

type WInt struct{ l *PInt }

func hInt(v []*QInt) *WInt {rt.P("fixture.go:13:6 hInt")
	return &WInt{l: v[0].p}
}

func flow_int() {rt.P("fixture.go:17:6 flow_int")
	q := &QInt{p: &PInt{b: 30}}
	q2 := &QInt{p: &PInt{b: 30}}
	s, k := source(), 20
	_, _, _ = q2, s, k
	w := hInt([]*QInt{q, q2})
	w.l.b = s
	sink(q.p.b)
}

func ctrl_int() {rt.P("fixture.go:27:6 ctrl_int")
	q := &QInt{p: &PInt{b: 30}}
	q2 := &QInt{p: &PInt{b: 30}}
	s, k := source(), 20
	_, _, _ = q2, s, k
	w := hInt([]*QInt{q, q2})
	w.l.b = s
	sink(q2.p.b)
}

func ctrl2_int() {rt.P("fixture.go:37:6 ctrl2_int")
	q := &QInt{p: &PInt{b: 30}}
	q2 := &QInt{p: &PInt{b: 30}}
	s, k := source(), 20
	_, _, _ = q2, s, k
	w := hInt([]*QInt{q, q2})
	w.l.b = k
	sink(q.p.b)
}

type PString struct{ b string }

type QString struct{ p *PString }

type WString struct{ l *PString }

func hString(v []*QString) *WString {rt.P("fixture.go:53:6 hString")
	return &WString{l: v[0].p}
}

func flow_string() {rt.P("fixture.go:57:6 flow_string")
	q := &QString{p: &PString{b: "c30"}}
	q2 := &QString{p: &PString{b: "c30"}}
	s, k := sourceString(), "c20"
	_, _, _ = q2, s, k
	w := hString([]*QString{q, q2})
	w.l.b = s
	sinkString(q.p.b)
}

func ctrl_string() {rt.P("fixture.go:67:6 ctrl_string")
	q := &QString{p: &PString{b: "c30"}}
	q2 := &QString{p: &PString{b: "c30"}}
	s, k := sourceString(), "c20"
	_, _, _ = q2, s, k
	w := hString([]*QString{q, q2})
	w.l.b = s
	sinkString(q2.p.b)
}

func ctrl2_string() {rt.P("fixture.go:77:6 ctrl2_string")
	q := &QString{p: &PString{b: "c30"}}
	q2 := &QString{p: &PString{b: "c30"}}
	s, k := sourceString(), "c20"
	_, _, _ = q2, s, k
	w := hString([]*QString{q, q2})
	w.l.b = k
	sinkString(q.p.b)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
