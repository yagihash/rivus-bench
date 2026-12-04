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
