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

type flowGetter interface{ get() int }

type flowG struct{ n int }

func (g flowG) get() int {rt.P("fixture.go:42:16 flowG.get")
	return g.n
}

func flow_assert_interface() {rt.P("fixture.go:46:6 flow_assert_interface")
	x := source()
	u := 20
	_ = u
	var i any = flowG{n: x}
	s, ok := i.(flowGetter)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:59:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	var i any = flowG{n: x}
	s, ok := i.(flowGetter)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_assert_interface": flow_assert_interface,
	"ctrl_1": ctrl_1,
}
