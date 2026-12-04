package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// = stores into an existing variable; a store through a pointer changes the variable it points to.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	x := 0
	x = 1
	if rt.D() {
		x = 2
	}
	rt.T(10 + x)
	p := &x
	*p = 3
	rt.T(10 + x)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_assign_keep() {rt.P("fixture.go:21:6 flow_assign_keep")
	x := source()
	y := 20
	z := 30
	u := 40
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sink(x)
}

func flow_assign_copy() {rt.P("fixture.go:37:6 flow_assign_copy")
	x := 10
	y := source()
	z := 30
	u := 40
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sink(x)
}

func flow_assign_pointer() {rt.P("fixture.go:53:6 flow_assign_pointer")
	x := 10
	y := 20
	z := source()
	u := 40
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sink(x)
}

func ctrl_1() {rt.P("fixture.go:69:6 ctrl_1")
	x := 10
	y := 20
	z := 30
	u := source()
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sink(x)
}

var flowVariants = map[string]func(){
	"flow_assign_keep": flow_assign_keep,
	"flow_assign_copy": flow_assign_copy,
	"flow_assign_pointer": flow_assign_pointer,
	"ctrl_1": ctrl_1,
}
