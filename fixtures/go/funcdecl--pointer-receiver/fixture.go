package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A method with a pointer receiver changes the value it is called on; c.bump() takes &c
// itself, and a nil receiver reaches the method, which can handle it.
type counter struct{ n int }

func (c *counter) bump() {rt.P("fixture.go:9:19 counter.bump")
	if c == nil {
		rt.T(2)
		return
	}
	c.n++
}

func fixture() {rt.P("fixture.go:17:6 fixture")
	rt.T(1)
	c := counter{}
	c.bump()
	rt.T(10 + c.n)
	var p *counter
	if rt.D() {
		p = &c
	}
	p.bump()
	rt.T(9)
}
