package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// := declares new variables; in an inner scope it declares another variable of the same
// name, and in a list with at least one new name it assigns the old ones.
func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
	a := value(1)
	if rt.D() {
		a := value(2)
		rt.T(10 + a)
	}
	b, a := value(3), 4
	rt.T(10 + a + b)
}

func value(n int) int {rt.P("fixture.go:18:6 value")
	rt.T(20 + n)
	return n
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_define_old() {rt.P("fixture.go:25:6 flow_define_old")
	a := source()
	x := 40
	if rt.D() {
		x := 20
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sink(r)
}

func flow_define_store() {rt.P("fixture.go:43:6 flow_define_store")
	a := 10
	x := 40
	if rt.D() {
		x := 20
		_ = x
	}
	b, a := a, source()
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sink(r)
}

func flow_define_outer() {rt.P("fixture.go:61:6 flow_define_outer")
	a := 10
	x := source()
	if rt.D() {
		x := 20
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:79:6 ctrl_1")
	a := 10
	x := 40
	if rt.D() {
		x := source()
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_define_old": flow_define_old,
	"flow_define_store": flow_define_store,
	"flow_define_outer": flow_define_outer,
	"ctrl_1": ctrl_1,
}
