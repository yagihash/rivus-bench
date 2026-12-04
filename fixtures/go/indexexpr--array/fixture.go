package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	a := [3]int{10, 20, 30}
	i := 1
	if rt.D() {
		i = 2
	}
	// The index is a variable, the element is a copy; writing it changes the array only.
	b := a[i]
	a[i] = 0
	rt.T(b)
	rt.T(a[i])
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_array_first() {rt.P("fixture.go:22:6 flow_array_first")
	var a [2]int
	a[0] = source()
	a[1] = 20
	c := 30
	u := 40
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	sink(r)
}

func flow_array_second() {rt.P("fixture.go:40:6 flow_array_second")
	var a [2]int
	a[0] = 10
	a[1] = source()
	c := 30
	u := 40
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	sink(r)
}

func flow_array_pointer() {rt.P("fixture.go:58:6 flow_array_pointer")
	var a [2]int
	a[0] = 10
	a[1] = 20
	c := source()
	u := 40
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:76:6 ctrl_1")
	var a [2]int
	a[0] = 10
	a[1] = 20
	c := 30
	u := source()
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_array_first": flow_array_first,
	"flow_array_second": flow_array_second,
	"flow_array_pointer": flow_array_pointer,
	"ctrl_1": ctrl_1,
}
