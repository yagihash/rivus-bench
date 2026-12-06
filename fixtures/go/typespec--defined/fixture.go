package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A defined type has the methods declared for it, and none of its underlying type's.
type celsius float64

func (c celsius) warm() bool {rt.P("fixture.go:8:18 celsius.warm")
	rt.T(2)
	return c > 20
}

func fixture() {rt.P("fixture.go:13:6 fixture")
	rt.T(1)
	c := celsius(10)
	if rt.D() {
		c = 25
	}
	if c.warm() {
		rt.T(3)
	}
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowNum int

func (n flowNum) val() int {rt.P("fixture.go:28:18 flowNum.val")
	return int(n)
}

func flow_defined_receiver() {rt.P("fixture.go:32:6 flow_defined_receiver")
	x := source()
	u := 20
	_ = u
	n := flowNum(x)
	r := n.val()
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:41:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	n := flowNum(x)
	r := n.val()
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_defined_receiver": flow_defined_receiver,
	"ctrl_1": ctrl_1,
}
