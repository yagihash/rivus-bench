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

func flow_define_old_string() {rt.P("fixture.go:79:6 flow_define_old_string")
	a := sourceString()
	x := "c40"
	if rt.D() {
		x := "c20"
		_ = x
	}
	b, a := a, "c30"
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sinkString(r)
}

func flow_define_store_string() {rt.P("fixture.go:97:6 flow_define_store_string")
	a := "c10"
	x := "c40"
	if rt.D() {
		x := "c20"
		_ = x
	}
	b, a := a, sourceString()
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sinkString(r)
}

func flow_define_outer_string() {rt.P("fixture.go:115:6 flow_define_outer_string")
	a := "c10"
	x := sourceString()
	if rt.D() {
		x := "c20"
		_ = x
	}
	b, a := a, "c30"
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:133:6 ctrl_1")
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

func ctrl_2() {rt.P("fixture.go:151:6 ctrl_2")
	a := "c10"
	x := "c40"
	if rt.D() {
		x := sourceString()
		_ = x
	}
	b, a := a, "c30"
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_define_old": flow_define_old,
	"flow_define_store": flow_define_store,
	"flow_define_outer": flow_define_outer,
	"flow_define_old_string": flow_define_old_string,
	"flow_define_store_string": flow_define_store_string,
	"flow_define_outer_string": flow_define_outer_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
