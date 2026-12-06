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

type flowNum_flow_defined_receiver int

func (n flowNum_flow_defined_receiver) val() int {rt.P("fixture.go:28:40 flowNum_flow_defined_receiver.val")
	return int(n)
}

func flow_defined_receiver() {rt.P("fixture.go:32:6 flow_defined_receiver")
	x := source()
	u := 20
	_ = u
	n := flowNum_flow_defined_receiver(x)
	r := n.val()
	sink(r)
}

type flowNum_flow_defined_receiver_string string

func (n flowNum_flow_defined_receiver_string) val() string {rt.P("fixture.go:43:47 flowNum_flow_defined_receiver_string.val")
	return string(n)
}

func flow_defined_receiver_string() {rt.P("fixture.go:47:6 flow_defined_receiver_string")
	x := sourceString()
	u := "c20"
	_ = u
	n := flowNum_flow_defined_receiver_string(x)
	r := n.val()
	sinkString(r)
}

type flowNum_ctrl_1 int

func (n flowNum_ctrl_1) val() int {rt.P("fixture.go:58:25 flowNum_ctrl_1.val")
	return int(n)
}

func ctrl_1() {rt.P("fixture.go:62:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	n := flowNum_ctrl_1(x)
	r := n.val()
	sink(r)
}

type flowNum_ctrl_2 string

func (n flowNum_ctrl_2) val() string {rt.P("fixture.go:73:25 flowNum_ctrl_2.val")
	return string(n)
}

func ctrl_2() {rt.P("fixture.go:77:6 ctrl_2")
	x := "c10"
	u := sourceString()
	_ = u
	n := flowNum_ctrl_2(x)
	r := n.val()
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_defined_receiver": flow_defined_receiver,
	"flow_defined_receiver_string": flow_defined_receiver_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
