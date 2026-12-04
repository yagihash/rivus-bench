package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A method of an embedded field is promoted: the call on the outer value is a call of the inner one.
type inner struct{}

func (inner) hello() {rt.P("fixture.go:8:14 inner.hello")
	rt.T(2)
}

type outer struct{ inner }

func fixture() {rt.P("fixture.go:14:6 fixture")
	rt.T(1)
	o := outer{}
	if rt.D() {
		o.hello()
	}
	rt.T(9)
}
