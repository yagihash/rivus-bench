package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	var a [4]int
	// Slicing an array needs it addressable, and the slice aliases it.
	t := a[:]
	if rt.D() {
		t[2] = 5
	}
	rt.T(10 + a[2])
	rt.T(10 + len(t))
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_array_keep() {rt.P("fixture.go:20:6 flow_array_keep")
	a := [2]int{source(), 20}
	t := a[:]
	c := 30
	if rt.D() {
		t[0] = c
	}
	r := a[0]
	sink(r)
}

func flow_array_shared() {rt.P("fixture.go:31:6 flow_array_shared")
	a := [2]int{10, 20}
	t := a[:]
	c := source()
	if rt.D() {
		t[0] = c
	}
	r := a[0]
	sink(r)
}

func flow_array_keep_string() {rt.P("fixture.go:42:6 flow_array_keep_string")
	a := [2]string{sourceString(), "c20"}
	t := a[:]
	c := "c30"
	if rt.D() {
		t[0] = c
	}
	r := a[0]
	sinkString(r)
}

func flow_array_shared_string() {rt.P("fixture.go:53:6 flow_array_shared_string")
	a := [2]string{"c10", "c20"}
	t := a[:]
	c := sourceString()
	if rt.D() {
		t[0] = c
	}
	r := a[0]
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:64:6 ctrl_1")
	a := [2]int{10, source()}
	t := a[:]
	c := 30
	if rt.D() {
		t[0] = c
	}
	r := a[0]
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:75:6 ctrl_2")
	a := [2]string{"c10", sourceString()}
	t := a[:]
	c := "c30"
	if rt.D() {
		t[0] = c
	}
	r := a[0]
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_array_keep": flow_array_keep,
	"flow_array_shared": flow_array_shared,
	"flow_array_keep_string": flow_array_keep_string,
	"flow_array_shared_string": flow_array_shared_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
