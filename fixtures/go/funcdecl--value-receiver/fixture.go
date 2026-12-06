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

type flowVal_flow_receiver_copy struct{ n int }

func (c flowVal_flow_receiver_copy) get() int {rt.P("fixture.go:31:37 flowVal_flow_receiver_copy.get")
	return c.n
}

func (c flowVal_flow_receiver_copy) bump(d int) int {rt.P("fixture.go:35:37 flowVal_flow_receiver_copy.bump")
	c.n += d
	return c.n
}

func flow_receiver_copy() {rt.P("fixture.go:40:6 flow_receiver_copy")
	c := flowVal_flow_receiver_copy{n: source()}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

type flowVal_flow_receiver_copy_string struct{ n string }

func (c flowVal_flow_receiver_copy_string) get() string {rt.P("fixture.go:53:44 flowVal_flow_receiver_copy_string.get")
	return c.n
}

func (c flowVal_flow_receiver_copy_string) bump(d string) string {rt.P("fixture.go:57:44 flowVal_flow_receiver_copy_string.bump")
	c.n += d
	return c.n
}

func flow_receiver_copy_string() {rt.P("fixture.go:62:6 flow_receiver_copy_string")
	c := flowVal_flow_receiver_copy_string{n: sourceString()}
	d := "c20"
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sinkString(r)
}

type flowVal_ctrl_1 struct{ n int }

func (c flowVal_ctrl_1) get() int {rt.P("fixture.go:75:25 flowVal_ctrl_1.get")
	return c.n
}

func (c flowVal_ctrl_1) bump(d int) int {rt.P("fixture.go:79:25 flowVal_ctrl_1.bump")
	c.n += d
	return c.n
}

func ctrl_1() {rt.P("fixture.go:84:6 ctrl_1")
	c := flowVal_ctrl_1{n: 10}
	d := source()
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

type flowVal_ctrl_2 struct{ n string }

func (c flowVal_ctrl_2) get() string {rt.P("fixture.go:97:25 flowVal_ctrl_2.get")
	return c.n
}

func (c flowVal_ctrl_2) bump(d string) string {rt.P("fixture.go:101:25 flowVal_ctrl_2.bump")
	c.n += d
	return c.n
}

func ctrl_2() {rt.P("fixture.go:106:6 ctrl_2")
	c := flowVal_ctrl_2{n: "c10"}
	d := sourceString()
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_receiver_copy": flow_receiver_copy,
	"flow_receiver_copy_string": flow_receiver_copy_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
