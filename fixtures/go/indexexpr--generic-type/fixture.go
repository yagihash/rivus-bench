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
