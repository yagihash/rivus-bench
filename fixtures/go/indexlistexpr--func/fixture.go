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
	n := 1
	if rt.D() {
		n = 2
	}
	// Both type arguments are given; double is called by the generic function through its parameter.
	s := convert[int, string](n, double)
	rt.T(10 + len(s))
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowApply[A, B any](a A, f func(A) B) B {rt.P("fixture.go:42:6 flowApply")
	return f(a)
}

func flow_generic_call() {rt.P("fixture.go:46:6 flow_generic_call")
	x := source()
	u := 20
	_ = u
	f := func(v int) int {rt.P("fixture.go:50:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
}

func flow_generic_call_string() {rt.P("fixture.go:57:6 flow_generic_call_string")
	x := sourceString()
	u := "c20"
	_ = u
	f := func(v string) string {rt.P("fixture.go:61:7 func-lit")
		return v
	}
	r := flowApply[string, string](x, f)
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:68:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	f := func(v int) int {rt.P("fixture.go:72:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:79:6 ctrl_2")
	x := "c10"
	u := sourceString()
	_ = u
	f := func(v string) string {rt.P("fixture.go:83:7 func-lit")
		return v
	}
	r := flowApply[string, string](x, f)
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_generic_call": flow_generic_call,
	"flow_generic_call_string": flow_generic_call_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
