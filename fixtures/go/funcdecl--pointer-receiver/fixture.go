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

type flowPtr_flow_receiver_keep struct{ n int }

func (c *flowPtr_flow_receiver_keep) set(v int) {rt.P("fixture.go:34:38 flowPtr_flow_receiver_keep.set")
	c.n = v
}

func flow_receiver_keep() {rt.P("fixture.go:38:6 flow_receiver_keep")
	c := flowPtr_flow_receiver_keep{n: source()}
	v := 20
	u := 30
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sink(r)
}

type flowPtr_flow_receiver_shared struct{ n int }

func (c *flowPtr_flow_receiver_shared) set(v int) {rt.P("fixture.go:52:40 flowPtr_flow_receiver_shared.set")
	c.n = v
}

func flow_receiver_shared() {rt.P("fixture.go:56:6 flow_receiver_shared")
	c := flowPtr_flow_receiver_shared{n: 10}
	v := source()
	u := 30
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sink(r)
}

type flowPtr_flow_receiver_keep_string struct{ n string }

func (c *flowPtr_flow_receiver_keep_string) set(v string) {rt.P("fixture.go:70:45 flowPtr_flow_receiver_keep_string.set")
	c.n = v
}

func flow_receiver_keep_string() {rt.P("fixture.go:74:6 flow_receiver_keep_string")
	c := flowPtr_flow_receiver_keep_string{n: sourceString()}
	v := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sinkString(r)
}

type flowPtr_flow_receiver_shared_string struct{ n string }

func (c *flowPtr_flow_receiver_shared_string) set(v string) {rt.P("fixture.go:88:47 flowPtr_flow_receiver_shared_string.set")
	c.n = v
}

func flow_receiver_shared_string() {rt.P("fixture.go:92:6 flow_receiver_shared_string")
	c := flowPtr_flow_receiver_shared_string{n: "c10"}
	v := sourceString()
	u := "c30"
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sinkString(r)
}

type flowPtr_ctrl_1 struct{ n int }

func (c *flowPtr_ctrl_1) set(v int) {rt.P("fixture.go:106:26 flowPtr_ctrl_1.set")
	c.n = v
}

func ctrl_1() {rt.P("fixture.go:110:6 ctrl_1")
	c := flowPtr_ctrl_1{n: 10}
	v := 20
	u := source()
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sink(r)
}

type flowPtr_ctrl_2 struct{ n string }

func (c *flowPtr_ctrl_2) set(v string) {rt.P("fixture.go:124:26 flowPtr_ctrl_2.set")
	c.n = v
}

func ctrl_2() {rt.P("fixture.go:128:6 ctrl_2")
	c := flowPtr_ctrl_2{n: "c10"}
	v := "c20"
	u := sourceString()
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_receiver_keep": flow_receiver_keep,
	"flow_receiver_shared": flow_receiver_shared,
	"flow_receiver_keep_string": flow_receiver_keep_string,
	"flow_receiver_shared_string": flow_receiver_shared_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
