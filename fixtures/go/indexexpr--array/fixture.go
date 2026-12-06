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

func flow_array_first_string() {rt.P("fixture.go:76:6 flow_array_first_string")
	var a [2]string
	a[0] = sourceString()
	a[1] = "c20"
	c := "c30"
	u := "c40"
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	sinkString(r)
}

func flow_array_second_string() {rt.P("fixture.go:94:6 flow_array_second_string")
	var a [2]string
	a[0] = "c10"
	a[1] = sourceString()
	c := "c30"
	u := "c40"
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	sinkString(r)
}

func flow_array_pointer_string() {rt.P("fixture.go:112:6 flow_array_pointer_string")
	var a [2]string
	a[0] = "c10"
	a[1] = "c20"
	c := sourceString()
	u := "c40"
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:130:6 ctrl_1")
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

func ctrl_2() {rt.P("fixture.go:148:6 ctrl_2")
	var a [2]string
	a[0] = "c10"
	a[1] = "c20"
	c := "c30"
	u := sourceString()
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_array_first": flow_array_first,
	"flow_array_second": flow_array_second,
	"flow_array_pointer": flow_array_pointer,
	"flow_array_first_string": flow_array_first_string,
	"flow_array_second_string": flow_array_second_string,
	"flow_array_pointer_string": flow_array_pointer_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
