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
