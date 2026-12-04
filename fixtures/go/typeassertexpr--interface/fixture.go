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
	// Asserting to an interface type asks whether the dynamic type has the method; the call
	// that follows goes to the dynamic type's method.
	n, ok := x.(Namer)
	if ok {
		m := n.Name()
		rt.T(10 + m)
	} else {
		rt.T(3)
	}
	rt.T(9)
}
