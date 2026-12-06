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
	// The comma-ok form never panics: a failed assertion gives the zero value and false.
	a, ok := x.(A)
	if ok {
		rt.T(2)
	} else {
		rt.T(3)
	}
	_ = a
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_assert_value() {rt.P("fixture.go:37:6 flow_assert_value")
	x := source()
	u := 20
	_ = u
	var i any = x
	if rt.D() {
		i = 2.5
	}
	v, ok := i.(int)
	if !ok {
		v = -5
	}
	sink(v)
}

func flow_assert_value_string() {rt.P("fixture.go:52:6 flow_assert_value_string")
	x := sourceString()
	u := "c20"
	_ = u
	var i any = x
	if rt.D() {
		i = 2.5
	}
	v, ok := i.(string)
	if !ok {
		v = "mark"
	}
	sinkString(v)
}

func ctrl_1() {rt.P("fixture.go:67:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	var i any = x
	if rt.D() {
		i = 2.5
	}
	v, ok := i.(int)
	if !ok {
		v = -5
	}
	sink(v)
}

func ctrl_2() {rt.P("fixture.go:82:6 ctrl_2")
	x := "c10"
	u := sourceString()
	_ = u
	var i any = x
	if rt.D() {
		i = 2.5
	}
	v, ok := i.(string)
	if !ok {
		v = "mark"
	}
	sinkString(v)
}

var flowVariants = map[string]func(){
	"flow_assert_value": flow_assert_value,
	"flow_assert_value_string": flow_assert_value_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
