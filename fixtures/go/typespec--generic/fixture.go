package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A generic type has one method set for every instantiation.
type box[T any] struct{ v T }

func (b box[T]) get() T {rt.P("fixture.go:8:17 box.get")
	rt.T(2)
	return b.v
}

func fixture() {rt.P("fixture.go:13:6 fixture")
	rt.T(1)
	n := box[int]{1}.get()
	if rt.D() {
		s := box[string]{"s"}.get()
		rt.T(10 + len(s))
	}
	rt.T(10 + n)
}
