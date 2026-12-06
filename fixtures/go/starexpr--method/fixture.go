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

type flowAcc_flow_method_deref struct{ base int }

func (a flowAcc_flow_method_deref) add(n int) int {rt.P("fixture.go:39:36 flowAcc_flow_method_deref.add")
	return a.base + n
}

func flow_method_deref() {rt.P("fixture.go:43:6 flow_method_deref")
	acc := flowAcc_flow_method_deref{base: source()}
	p := &acc
	n := 20
	u := 30
	_ = u
	r := p.add(n)
	sink(r)
}

type flowAcc_flow_method_arg struct{ base int }

func (a flowAcc_flow_method_arg) add(n int) int {rt.P("fixture.go:55:34 flowAcc_flow_method_arg.add")
	return a.base + n
}

func flow_method_arg() {rt.P("fixture.go:59:6 flow_method_arg")
	acc := flowAcc_flow_method_arg{base: 10}
	p := &acc
	n := source()
	u := 30
	_ = u
	r := p.add(n)
	sink(r)
}

type flowAcc_flow_method_deref_string struct{ base string }

func (a flowAcc_flow_method_deref_string) add(n string) string {rt.P("fixture.go:71:43 flowAcc_flow_method_deref_string.add")
	return a.base + n
}

func flow_method_deref_string() {rt.P("fixture.go:75:6 flow_method_deref_string")
	acc := flowAcc_flow_method_deref_string{base: sourceString()}
	p := &acc
	n := "c20"
	u := "c30"
	_ = u
	r := p.add(n)
	sinkString(r)
}

type flowAcc_flow_method_arg_string struct{ base string }

func (a flowAcc_flow_method_arg_string) add(n string) string {rt.P("fixture.go:87:41 flowAcc_flow_method_arg_string.add")
	return a.base + n
}

func flow_method_arg_string() {rt.P("fixture.go:91:6 flow_method_arg_string")
	acc := flowAcc_flow_method_arg_string{base: "c10"}
	p := &acc
	n := sourceString()
	u := "c30"
	_ = u
	r := p.add(n)
	sinkString(r)
}

type flowAcc_ctrl_1 struct{ base int }

func (a flowAcc_ctrl_1) add(n int) int {rt.P("fixture.go:103:25 flowAcc_ctrl_1.add")
	return a.base + n
}

func ctrl_1() {rt.P("fixture.go:107:6 ctrl_1")
	acc := flowAcc_ctrl_1{base: 10}
	p := &acc
	n := 20
	u := source()
	_ = u
	r := p.add(n)
	sink(r)
}

type flowAcc_ctrl_2 struct{ base string }

func (a flowAcc_ctrl_2) add(n string) string {rt.P("fixture.go:119:25 flowAcc_ctrl_2.add")
	return a.base + n
}

func ctrl_2() {rt.P("fixture.go:123:6 ctrl_2")
	acc := flowAcc_ctrl_2{base: "c10"}
	p := &acc
	n := "c20"
	u := sourceString()
	_ = u
	r := p.add(n)
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_method_deref": flow_method_deref,
	"flow_method_arg": flow_method_arg,
	"flow_method_deref_string": flow_method_deref_string,
	"flow_method_arg_string": flow_method_arg_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
