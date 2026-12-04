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
	// The single-value form panics when the assertion fails: the run ends in the panic.
	a := x.(A)
	rt.T(2)
	_ = a
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_assert_single() {rt.P("fixture.go:33:6 flow_assert_single")
	x := source()
	y := 20
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	sink(v)
}

func ctrl_1() {rt.P("fixture.go:43:6 ctrl_1")
	x := 10
	y := source()
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	sink(v)
}

var flowVariants = map[string]func(){
	"flow_assert_single": flow_assert_single,
	"ctrl_1": ctrl_1,
}
