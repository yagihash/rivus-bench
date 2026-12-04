package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A method with a value receiver works on a copy, so the caller's value stays. Called
// through a pointer it copies *p first, and a nil pointer panics in the caller, before
// the method is entered.
type counter struct{ n int }

func (c counter) bump() int {rt.P("fixture.go:10:18 counter.bump")
	c.n++
	return c.n
}

func fixture() {rt.P("fixture.go:15:6 fixture")
	rt.T(1)
	c := counter{}
	rt.T(10 + c.bump())
	rt.T(10 + c.n)
	var p *counter
	if rt.D() {
		p = &c
	}
	rt.T(10 + p.bump())
}
