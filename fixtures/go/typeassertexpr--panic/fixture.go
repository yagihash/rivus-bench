package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

type Namer interface {
	Name() int
}

type A struct{}

func (A) Name() int {rt.P("fixture.go:11:10 A.Name")
	rt.T(5)
	return 1
}

type B struct{}

func fixture() {rt.P("fixture.go:18:6 fixture")
	rt.T(1)
	var x any = A{}
	if rt.D() {
		x = B{}
	}
	// The single-value form panics when the assertion fails: the run ends in the panic.
	a := x.(A)
	rt.T(2)
	_ = a
	rt.T(9)
}
