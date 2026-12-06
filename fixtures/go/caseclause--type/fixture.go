package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// pick answers nil or a value of one of four dynamic types from four decisions.
func pick() any {rt.P("fixture.go:6:6 pick")
	if rt.D() {
		return nil
	}
	if rt.D() {
		return 1
	}
	if rt.D() {
		return "s"
	}
	if rt.D() {
		return true
	}
	return 1.5
}

func fixture() {rt.P("fixture.go:22:6 fixture")
	rt.T(1)
	switch v := pick().(type) {
	case int:
		_ = v
		rt.T(2)
	case string, bool:
		_ = v
		rt.T(3)
	case nil:
		_ = v
		rt.T(4)
	default:
		_ = v
		rt.T(5)
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_type_bound() {rt.P("fixture.go:43:6 flow_type_bound")
	x := source()
	c := 30
	u := 40
	_ = u
	var i any = x
	if c >= 0 && rt.D() {
		i = "s"
	}
	r := 0
	switch v := i.(type) {
	case int:
		r = v
	case string:
		r = 20
	}
	sink(r)
}

func flow_type_other() {rt.P("fixture.go:62:6 flow_type_other")
	x := 10
	c := 30
	u := 40
	_ = u
	var i any = x
	if c >= 0 && rt.D() {
		i = "s"
	}
	r := 0
	switch v := i.(type) {
	case int:
		r = v
	case string:
		r = source()
	}
	sink(r)
}

func flow_type_select() {rt.P("fixture.go:81:6 flow_type_select")
	x := 10
	c := source()
	u := 40
	_ = u
	var i any = x
	if c >= 0 && rt.D() {
		i = "s"
	}
	r := 0
	switch v := i.(type) {
	case int:
		r = v
	case string:
		r = 20
	}
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:100:6 ctrl_1")
	x := 10
	c := 30
	u := source()
	_ = u
	var i any = x
	if c >= 0 && rt.D() {
		i = "s"
	}
	r := 0
	switch v := i.(type) {
	case int:
		r = v
	case string:
		r = 20
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_type_bound": flow_type_bound,
	"flow_type_other": flow_type_other,
	"flow_type_select": flow_type_select,
	"ctrl_1": ctrl_1,
}
