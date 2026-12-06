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

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowVal struct{ n int }

func (c flowVal) get() int {rt.P("fixture.go:31:18 flowVal.get")
	return c.n
}

func (c flowVal) bump(d int) int {rt.P("fixture.go:35:18 flowVal.bump")
	c.n += d
	return c.n
}

func flow_receiver_copy() {rt.P("fixture.go:40:6 flow_receiver_copy")
	c := flowVal{n: source()}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:51:6 ctrl_1")
	c := flowVal{n: 10}
	d := source()
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_receiver_copy": flow_receiver_copy,
	"ctrl_1": ctrl_1,
}
