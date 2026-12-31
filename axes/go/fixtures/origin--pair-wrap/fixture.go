package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--pair-wrap: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ v int }

type PairInt struct{ a, b *objInt }

func pairInt() *PairInt {rt.P("fixture.go:11:6 pairInt")
	t := &objInt{v: 30}
	return &PairInt{a: t, b: t}
}

func wrapInt() *PairInt {rt.P("fixture.go:16:6 wrapInt")
	return pairInt()
}

func flow_int() {rt.P("fixture.go:20:6 flow_int")
	w := wrapInt()
	w2 := wrapInt()
	s, k := source(), 20
	_, _, _ = w2, s, k
	w.a.v = s
	sink(w.b.v)
}

func ctrl_int() {rt.P("fixture.go:29:6 ctrl_int")
	w := wrapInt()
	w2 := wrapInt()
	s, k := source(), 20
	_, _, _ = w2, s, k
	w.a.v = s
	sink(w2.b.v)
}

func ctrl2_int() {rt.P("fixture.go:38:6 ctrl2_int")
	w := wrapInt()
	w2 := wrapInt()
	s, k := source(), 20
	_, _, _ = w2, s, k
	w.a.v = k
	sink(w.b.v)
}

type objString struct{ v string }

type PairString struct{ a, b *objString }

func pairString() *PairString {rt.P("fixture.go:51:6 pairString")
	t := &objString{v: "c30"}
	return &PairString{a: t, b: t}
}

func wrapString() *PairString {rt.P("fixture.go:56:6 wrapString")
	return pairString()
}

func flow_string() {rt.P("fixture.go:60:6 flow_string")
	w := wrapString()
	w2 := wrapString()
	s, k := sourceString(), "c20"
	_, _, _ = w2, s, k
	w.a.v = s
	sinkString(w.b.v)
}

func ctrl_string() {rt.P("fixture.go:69:6 ctrl_string")
	w := wrapString()
	w2 := wrapString()
	s, k := sourceString(), "c20"
	_, _, _ = w2, s, k
	w.a.v = s
	sinkString(w2.b.v)
}

func ctrl2_string() {rt.P("fixture.go:78:6 ctrl2_string")
	w := wrapString()
	w2 := wrapString()
	s, k := sourceString(), "c20"
	_, _, _ = w2, s, k
	w.a.v = k
	sinkString(w.b.v)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
