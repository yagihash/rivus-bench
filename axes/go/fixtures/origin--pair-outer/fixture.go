package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--pair-outer: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ v int }

type PairInt struct{ a, b *objInt }

func pairInt() *PairInt {rt.P("fixture.go:11:6 pairInt")
	t := &objInt{v: 30}
	return &PairInt{a: t, b: t}
}

type OuterInt struct{ p *PairInt }

func wrapInt() *OuterInt {rt.P("fixture.go:18:6 wrapInt")
	return &OuterInt{p: pairInt()}
}

func flow_int() {rt.P("fixture.go:22:6 flow_int")
	w := wrapInt()
	w2 := wrapInt()
	s, k := source(), 20
	_, _, _ = w2, s, k
	w.p.a.v = s
	sink(w.p.b.v)
}

func ctrl_int() {rt.P("fixture.go:31:6 ctrl_int")
	w := wrapInt()
	w2 := wrapInt()
	s, k := source(), 20
	_, _, _ = w2, s, k
	w.p.a.v = s
	sink(w2.p.b.v)
}

func ctrl2_int() {rt.P("fixture.go:40:6 ctrl2_int")
	w := wrapInt()
	w2 := wrapInt()
	s, k := source(), 20
	_, _, _ = w2, s, k
	w.p.a.v = k
	sink(w.p.b.v)
}

type objString struct{ v string }

type PairString struct{ a, b *objString }

func pairString() *PairString {rt.P("fixture.go:53:6 pairString")
	t := &objString{v: "c30"}
	return &PairString{a: t, b: t}
}

type OuterString struct{ p *PairString }

func wrapString() *OuterString {rt.P("fixture.go:60:6 wrapString")
	return &OuterString{p: pairString()}
}

func flow_string() {rt.P("fixture.go:64:6 flow_string")
	w := wrapString()
	w2 := wrapString()
	s, k := sourceString(), "c20"
	_, _, _ = w2, s, k
	w.p.a.v = s
	sinkString(w.p.b.v)
}

func ctrl_string() {rt.P("fixture.go:73:6 ctrl_string")
	w := wrapString()
	w2 := wrapString()
	s, k := sourceString(), "c20"
	_, _, _ = w2, s, k
	w.p.a.v = s
	sinkString(w2.p.b.v)
}

func ctrl2_string() {rt.P("fixture.go:82:6 ctrl2_string")
	w := wrapString()
	w2 := wrapString()
	s, k := sourceString(), "c20"
	_, _, _ = w2, s, k
	w.p.a.v = k
	sinkString(w.p.b.v)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
