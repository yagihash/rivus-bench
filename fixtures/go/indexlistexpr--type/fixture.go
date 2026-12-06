package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

type Pair[K comparable, V any] struct {
	k K
	v V
}

func (p Pair[K, V]) Value() V {rt.P("fixture.go:10:21 Pair.Value")
	rt.T(5)
	return p.v
}

func convert[A, B any](a A, f func(A) B) B {rt.P("fixture.go:15:6 convert")
	rt.T(6)
	return f(a)
}

func double(n int) string {rt.P("fixture.go:20:6 double")
	rt.T(7)
	if n > 1 {
		return "big"
	}
	return "small"
}

func fixture() {rt.P("fixture.go:28:6 fixture")
	rt.T(1)
	// Pair[string, int] has two type arguments: an IndexListExpr, not an IndexExpr.
	p := Pair[string, int]{"a", 1}
	if rt.D() {
		p.v = 2
	}
	n := p.Value()
	rt.T(10 + n)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPair[K, V any] struct {
	k K
	v V
}

func flow_generic_field() {rt.P("fixture.go:47:6 flow_generic_field")
	x := source()
	y := 20
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	sink(r)
}

func flow_generic_field_string() {rt.P("fixture.go:55:6 flow_generic_field_string")
	x := sourceString()
	y := "c20"
	p := flowPair[string, string]{k: y, v: x}
	r := p.v
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:63:6 ctrl_1")
	x := 10
	y := source()
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:71:6 ctrl_2")
	x := "c10"
	y := sourceString()
	p := flowPair[string, string]{k: y, v: x}
	r := p.v
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_generic_field": flow_generic_field,
	"flow_generic_field_string": flow_generic_field_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
