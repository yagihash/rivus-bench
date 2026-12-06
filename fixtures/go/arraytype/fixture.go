package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func first() {rt.P("fixture.go:5:6 first")
	rt.T(10)
}

func second() {rt.P("fixture.go:9:6 second")
	rt.T(20)
}

// An array type has no behaviour of its own; what it adds is value semantics: g := fs
// copies the array, so storing second into g[0] leaves fs[0] as first. An element is
// picked by a decision and called through the index.
func fixture() {rt.P("fixture.go:16:6 fixture")
	rt.T(1)
	fs := [2]func(){first, second}
	g := fs
	g[0] = second
	i := 0
	if rt.D() {
		i = 1
	}
	rt.T(2)
	fs[i]()
	g[0]()
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_array_copy() {rt.P("fixture.go:33:6 flow_array_copy")
	a := [2]int{source(), -5}
	b := a
	a[0] = 20
	sink(b[0])
}

func flow_array_copy_string() {rt.P("fixture.go:40:6 flow_array_copy_string")
	a := [2]string{sourceString(), "mark"}
	b := a
	a[0] = "c20"
	sinkString(b[0])
}

func ctrl_1() {rt.P("fixture.go:47:6 ctrl_1")
	a := [2]int{10, -5}
	b := a
	a[0] = source()
	sink(b[0])
}

func ctrl_2() {rt.P("fixture.go:54:6 ctrl_2")
	a := [2]string{"c10", "mark"}
	b := a
	a[0] = sourceString()
	sinkString(b[0])
}

var flowVariants = map[string]func(){
	"flow_array_copy": flow_array_copy,
	"flow_array_copy_string": flow_array_copy_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
