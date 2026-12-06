package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

type Box[T any] struct {
	v T
}

func (b Box[T]) Get() T {rt.P("fixture.go:9:17 Box.Get")
	rt.T(5)
	return b.v
}

func first[T any](xs []T) T {rt.P("fixture.go:14:6 first")
	rt.T(6)
	return xs[0]
}

func fixture() {rt.P("fixture.go:19:6 fixture")
	rt.T(1)
	// Box[int] is an index expression whose operand is a type.
	b := Box[int]{3}
	if rt.D() {
		b.v = 4
	}
	n := b.Get()
	rt.T(10 + n)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowBox[T any] struct {
	v T
	w T
}

func flow_generic_field() {rt.P("fixture.go:38:6 flow_generic_field")
	x := source()
	y := 20
	b := flowBox[int]{v: x, w: y}
	r := b.v
	sink(r)
}

func flow_generic_field_string() {rt.P("fixture.go:46:6 flow_generic_field_string")
	x := sourceString()
	y := "c20"
	b := flowBox[string]{v: x, w: y}
	r := b.v
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:54:6 ctrl_1")
	x := 10
	y := source()
	b := flowBox[int]{v: x, w: y}
	r := b.v
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:62:6 ctrl_2")
	x := "c10"
	y := sourceString()
	b := flowBox[string]{v: x, w: y}
	r := b.v
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_generic_field": flow_generic_field,
	"flow_generic_field_string": flow_generic_field_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
