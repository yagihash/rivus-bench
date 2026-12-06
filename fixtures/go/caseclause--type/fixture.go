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
		i = 1.5
	}
	r := 0
	switch v := i.(type) {
	case int:
		r = v
	case float64:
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
		i = 1.5
	}
	r := 0
	switch v := i.(type) {
	case int:
		r = v
	case float64:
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
		i = 1.5
	}
	r := 0
	switch v := i.(type) {
	case int:
		r = v
	case float64:
		r = 20
	}
	sink(r)
}

func flow_type_bound_string() {rt.P("fixture.go:100:6 flow_type_bound_string")
	x := sourceString()
	c := 30
	u := "c40"
	_ = u
	var i any = x
	if c >= 0 && rt.D() {
		i = 1.5
	}
	r := ""
	switch v := i.(type) {
	case string:
		r = v
	case float64:
		r = "c20"
	}
	sinkString(r)
}

func flow_type_other_string() {rt.P("fixture.go:119:6 flow_type_other_string")
	x := "c10"
	c := 30
	u := "c40"
	_ = u
	var i any = x
	if c >= 0 && rt.D() {
		i = 1.5
	}
	r := ""
	switch v := i.(type) {
	case string:
		r = v
	case float64:
		r = sourceString()
	}
	sinkString(r)
}

func flow_type_select_string() {rt.P("fixture.go:138:6 flow_type_select_string")
	x := "c10"
	c := source()
	u := "c40"
	_ = u
	var i any = x
	if c >= 0 && rt.D() {
		i = 1.5
	}
	r := ""
	switch v := i.(type) {
	case string:
		r = v
	case float64:
		r = "c20"
	}
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:157:6 ctrl_1")
	x := 10
	c := 30
	u := source()
	_ = u
	var i any = x
	if c >= 0 && rt.D() {
		i = 1.5
	}
	r := 0
	switch v := i.(type) {
	case int:
		r = v
	case float64:
		r = 20
	}
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:176:6 ctrl_2")
	x := "c10"
	c := 30
	u := sourceString()
	_ = u
	var i any = x
	if c >= 0 && rt.D() {
		i = 1.5
	}
	r := ""
	switch v := i.(type) {
	case string:
		r = v
	case float64:
		r = "c20"
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_type_bound": flow_type_bound,
	"flow_type_other": flow_type_other,
	"flow_type_select": flow_type_select,
	"flow_type_bound_string": flow_type_bound_string,
	"flow_type_other_string": flow_type_other_string,
	"flow_type_select_string": flow_type_select_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
