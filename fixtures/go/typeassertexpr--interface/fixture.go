package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

type Namer interface {
	Name() int
}

type A struct{}

func (A) Name() int {rt.P("fixture.go:11:10 A.Name")
	rt.T(5)
	return 1
}

type B struct{}

func fixture() {rt.P("fixture.go:18:6 fixture")
	rt.T(1)
	var x any = A{}
	if rt.D() {
		x = B{}
	}
	// Asserting to an interface type asks whether the dynamic type has the method; the call
	// that follows goes to the dynamic type's method.
	n, ok := x.(Namer)
	if ok {
		m := n.Name()
		rt.T(10 + m)
	} else {
		rt.T(3)
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowGetter_flow_assert_interface interface{ get() int }

type flowG_flow_assert_interface struct{ n int }

func (g flowG_flow_assert_interface) get() int {rt.P("fixture.go:42:38 flowG_flow_assert_interface.get")
	return g.n
}

func flow_assert_interface() {rt.P("fixture.go:46:6 flow_assert_interface")
	x := source()
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface{n: x}
	s, ok := i.(flowGetter_flow_assert_interface)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

type flowGetter_flow_assert_interface_string interface{ get() string }

type flowG_flow_assert_interface_string struct{ n string }

func (g flowG_flow_assert_interface_string) get() string {rt.P("fixture.go:63:45 flowG_flow_assert_interface_string.get")
	return g.n
}

func flow_assert_interface_string() {rt.P("fixture.go:67:6 flow_assert_interface_string")
	x := sourceString()
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

type flowGetter_ctrl_1 interface{ get() int }

type flowG_ctrl_1 struct{ n int }

func (g flowG_ctrl_1) get() int {rt.P("fixture.go:84:23 flowG_ctrl_1.get")
	return g.n
}

func ctrl_1() {rt.P("fixture.go:88:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	var i any = flowG_ctrl_1{n: x}
	s, ok := i.(flowGetter_ctrl_1)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

type flowGetter_ctrl_2 interface{ get() string }

type flowG_ctrl_2 struct{ n string }

func (g flowG_ctrl_2) get() string {rt.P("fixture.go:105:23 flowG_ctrl_2.get")
	return g.n
}

func ctrl_2() {rt.P("fixture.go:109:6 ctrl_2")
	x := "c10"
	u := sourceString()
	_ = u
	var i any = flowG_ctrl_2{n: x}
	s, ok := i.(flowGetter_ctrl_2)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_assert_interface": flow_assert_interface,
	"flow_assert_interface_string": flow_assert_interface_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
