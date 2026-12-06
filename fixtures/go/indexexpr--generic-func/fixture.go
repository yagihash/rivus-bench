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
	xs := []int{7, 8}
	// An explicit instantiation first[int] is an index expression whose operand is a function.
	n := first[int](xs)
	rt.T(10 + n)
	f := first[int]
	if rt.D() {
		m := f(xs)
		rt.T(10 + m)
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowIdent[T any](v T) T {rt.P("fixture.go:35:6 flowIdent")
	return v
}

func flow_generic_call() {rt.P("fixture.go:39:6 flow_generic_call")
	x := source()
	u := 20
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func flow_generic_call_string() {rt.P("fixture.go:47:6 flow_generic_call_string")
	x := sourceString()
	u := "c20"
	_ = u
	r := flowIdent[string](x)
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:55:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:63:6 ctrl_2")
	x := "c10"
	u := sourceString()
	_ = u
	r := flowIdent[string](x)
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_generic_call": flow_generic_call,
	"flow_generic_call_string": flow_generic_call_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
