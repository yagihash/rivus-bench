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

func flow_switch_bound() {rt.P("fixture.go:43:6 flow_switch_bound")
	x := source()
	u := 20
	_ = u
	var i any = x
	var r any = 0
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sink(r.(int))
}

func flow_switch_bound_string() {rt.P("fixture.go:58:6 flow_switch_bound_string")
	x := sourceString()
	u := "c20"
	_ = u
	var i any = x
	var r any = ""
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sinkString(r.(string))
}

func ctrl_1() {rt.P("fixture.go:73:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	var i any = x
	var r any = 0
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sink(r.(int))
}

func ctrl_2() {rt.P("fixture.go:88:6 ctrl_2")
	x := "c10"
	u := sourceString()
	_ = u
	var i any = x
	var r any = ""
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sinkString(r.(string))
}

var flowVariants = map[string]func(){
	"flow_switch_bound": flow_switch_bound,
	"flow_switch_bound_string": flow_switch_bound_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
