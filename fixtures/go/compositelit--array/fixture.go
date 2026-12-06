package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

type P struct {
	X, Y int
}

type L struct {
	P
	Next *L
}

func val(n int) int {rt.P("fixture.go:14:6 val")
	rt.T(5)
	return n
}

func fixture() {rt.P("fixture.go:19:6 fixture")
	rt.T(1)
	// [...] takes the length from the elements; an array is a value.
	a := [...]int{
		val(1),
		val(2),
		3,
	}
	b := a
	if rt.D() {
		b[0] = 9
	}
	rt.T(10 + len(a))
	rt.T(10 + a[0])
	rt.T(10 + b[0])
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_array_first() {rt.P("fixture.go:39:6 flow_array_first")
	a := [2]int{source(), 20}
	b := a
	a[0] = 30
	r := b[0]
	if rt.D() {
		r = b[1]
	}
	sink(r)
}

func flow_array_second() {rt.P("fixture.go:50:6 flow_array_second")
	a := [2]int{10, source()}
	b := a
	a[0] = 30
	r := b[0]
	if rt.D() {
		r = b[1]
	}
	sink(r)
}

func flow_array_first_string() {rt.P("fixture.go:61:6 flow_array_first_string")
	a := [2]string{sourceString(), "c20"}
	b := a
	a[0] = "c30"
	r := b[0]
	if rt.D() {
		r = b[1]
	}
	sinkString(r)
}

func flow_array_second_string() {rt.P("fixture.go:72:6 flow_array_second_string")
	a := [2]string{"c10", sourceString()}
	b := a
	a[0] = "c30"
	r := b[0]
	if rt.D() {
		r = b[1]
	}
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:83:6 ctrl_1")
	a := [2]int{10, 20}
	b := a
	a[0] = source()
	r := b[0]
	if rt.D() {
		r = b[1]
	}
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:94:6 ctrl_2")
	a := [2]string{"c10", "c20"}
	b := a
	a[0] = sourceString()
	r := b[0]
	if rt.D() {
		r = b[1]
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_array_first": flow_array_first,
	"flow_array_second": flow_array_second,
	"flow_array_first_string": flow_array_first_string,
	"flow_array_second_string": flow_array_second_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
