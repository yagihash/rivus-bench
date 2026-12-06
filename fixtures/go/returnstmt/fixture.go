package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	n, ok := pick()
	rt.T(100 + n)
	if ok {
		rt.T(2)
	}
	rt.T(9)
}

func pick() (n int, ok bool) {rt.P("fixture.go:15:6 pick")
	if rt.D() {
		return 1, true
	}
	if rt.D() {
		n = 2
		return
	}
	if rt.D() {
		return 3, false
	}
	return 4, true
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowPickflow_return_named(a, b int) (r int) {rt.P("fixture.go:31:6 flowPickflow_return_named")
	r = a
	if rt.D() {
		return b
	}
	return
}

func flow_return_named() {rt.P("fixture.go:39:6 flow_return_named")
	x := source()
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named(x, y)
	sink(r)
}

func flowPickflow_return_value(a, b int) (r int) {rt.P("fixture.go:48:6 flowPickflow_return_value")
	r = a
	if rt.D() {
		return b
	}
	return
}

func flow_return_value() {rt.P("fixture.go:56:6 flow_return_value")
	x := 10
	y := source()
	u := 30
	_ = u
	r := flowPickflow_return_value(x, y)
	sink(r)
}

func flowPickflow_return_named_string(a, b string) (r string) {rt.P("fixture.go:65:6 flowPickflow_return_named_string")
	r = a
	if rt.D() {
		return b
	}
	return
}

func flow_return_named_string() {rt.P("fixture.go:73:6 flow_return_named_string")
	x := sourceString()
	y := "c20"
	u := "c30"
	_ = u
	r := flowPickflow_return_named_string(x, y)
	sinkString(r)
}

func flowPickflow_return_value_string(a, b string) (r string) {rt.P("fixture.go:82:6 flowPickflow_return_value_string")
	r = a
	if rt.D() {
		return b
	}
	return
}

func flow_return_value_string() {rt.P("fixture.go:90:6 flow_return_value_string")
	x := "c10"
	y := sourceString()
	u := "c30"
	_ = u
	r := flowPickflow_return_value_string(x, y)
	sinkString(r)
}

func flowPickctrl_1(a, b int) (r int) {rt.P("fixture.go:99:6 flowPickctrl_1")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctrl_1() {rt.P("fixture.go:107:6 ctrl_1")
	x := 10
	y := 20
	u := source()
	_ = u
	r := flowPickctrl_1(x, y)
	sink(r)
}

func flowPickctrl_2(a, b string) (r string) {rt.P("fixture.go:116:6 flowPickctrl_2")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctrl_2() {rt.P("fixture.go:124:6 ctrl_2")
	x := "c10"
	y := "c20"
	u := sourceString()
	_ = u
	r := flowPickctrl_2(x, y)
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_return_named": flow_return_named,
	"flow_return_value": flow_return_value,
	"flow_return_named_string": flow_return_named_string,
	"flow_return_value_string": flow_return_value_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
