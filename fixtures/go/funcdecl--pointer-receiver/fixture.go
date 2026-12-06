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

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPtr struct{ n int }

func (c *flowPtr) set(v int) {rt.P("fixture.go:34:19 flowPtr.set")
	c.n = v
}

func flow_receiver_keep() {rt.P("fixture.go:38:6 flow_receiver_keep")
	c := flowPtr{n: source()}
	v := 20
	u := 30
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sink(r)
}

func flow_receiver_shared() {rt.P("fixture.go:50:6 flow_receiver_shared")
	c := flowPtr{n: 10}
	v := source()
	u := 30
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:62:6 ctrl_1")
	c := flowPtr{n: 10}
	v := 20
	u := source()
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_receiver_keep": flow_receiver_keep,
	"flow_receiver_shared": flow_receiver_shared,
	"ctrl_1": ctrl_1,
}
