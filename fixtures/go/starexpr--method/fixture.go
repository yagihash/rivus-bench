package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

type Counter struct {
	n int
}

// Inc has a pointer receiver (*Counter is a StarExpr in the receiver type): it changes the caller's value.
func (c *Counter) Inc() {rt.P("fixture.go:10:19 Counter.Inc")
	rt.T(5)
	c.n++
}

// Get has a value receiver: it works on a copy.
func (c Counter) Get() int {rt.P("fixture.go:16:18 Counter.Get")
	rt.T(6)
	return c.n
}

func fixture() {rt.P("fixture.go:21:6 fixture")
	rt.T(1)
	var c Counter
	if rt.D() {
		c.Inc()
	}
	p := &c
	p.Inc()
	// p.Get() is (*p).Get(): it copies the value the pointer points to.
	n := p.Get()
	rt.T(10 + n)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowAcc struct{ base int }

func (a flowAcc) add(n int) int {rt.P("fixture.go:39:18 flowAcc.add")
	return a.base + n
}

func flow_method_deref() {rt.P("fixture.go:43:6 flow_method_deref")
	acc := flowAcc{base: source()}
	p := &acc
	n := 20
	u := 30
	_ = u
	r := p.add(n)
	sink(r)
}

func flow_method_arg() {rt.P("fixture.go:53:6 flow_method_arg")
	acc := flowAcc{base: 10}
	p := &acc
	n := source()
	u := 30
	_ = u
	r := p.add(n)
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:63:6 ctrl_1")
	acc := flowAcc{base: 10}
	p := &acc
	n := 20
	u := source()
	_ = u
	r := p.add(n)
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_method_deref": flow_method_deref,
	"flow_method_arg": flow_method_arg,
	"ctrl_1": ctrl_1,
}
