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
	// The comma-ok form never panics: a failed assertion gives the zero value and false.
	a, ok := x.(A)
	if ok {
		rt.T(2)
	} else {
		rt.T(3)
	}
	_ = a
	rt.T(9)
}
