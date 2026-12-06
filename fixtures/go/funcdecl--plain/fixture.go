package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A function with a variadic parameter and named results: a bare return gives the results as they are.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	n := sum(1, 2)
	rt.T(10 + n)
	if rt.D() {
		n = sum()
		rt.T(10 + n)
	}
}

func sum(xs ...int) (total int) {rt.P("fixture.go:16:6 sum")
	for _, x := range xs {
		total += x
	}
	rt.T(2)
	return
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowPick_flow_param_result(a, b int, rest ...int) (r int) {rt.P("fixture.go:26:6 flowPick_flow_param_result")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func flow_param_result() {rt.P("fixture.go:35:6 flow_param_result")
	x := source()
	y := 20
	z := 30
	r := flowPick_flow_param_result(x, y)
	if rt.D() {
		r = flowPick_flow_param_result(x, y, z)
	}
	sink(r)
}

func flowPick_flow_variadic_arg(a, b int, rest ...int) (r int) {rt.P("fixture.go:46:6 flowPick_flow_variadic_arg")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func flow_variadic_arg() {rt.P("fixture.go:55:6 flow_variadic_arg")
	x := 10
	y := 20
	z := source()
	r := flowPick_flow_variadic_arg(x, y)
	if rt.D() {
		r = flowPick_flow_variadic_arg(x, y, z)
	}
	sink(r)
}

func flowPick_flow_param_result_string(a, b string, rest ...string) (r string) {rt.P("fixture.go:66:6 flowPick_flow_param_result_string")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func flow_param_result_string() {rt.P("fixture.go:75:6 flow_param_result_string")
	x := sourceString()
	y := "c20"
	z := "c30"
	r := flowPick_flow_param_result_string(x, y)
	if rt.D() {
		r = flowPick_flow_param_result_string(x, y, z)
	}
	sinkString(r)
}

func flowPick_flow_variadic_arg_string(a, b string, rest ...string) (r string) {rt.P("fixture.go:86:6 flowPick_flow_variadic_arg_string")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func flow_variadic_arg_string() {rt.P("fixture.go:95:6 flow_variadic_arg_string")
	x := "c10"
	y := "c20"
	z := sourceString()
	r := flowPick_flow_variadic_arg_string(x, y)
	if rt.D() {
		r = flowPick_flow_variadic_arg_string(x, y, z)
	}
	sinkString(r)
}

func flowPick_ctrl_1(a, b int, rest ...int) (r int) {rt.P("fixture.go:106:6 flowPick_ctrl_1")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctrl_1() {rt.P("fixture.go:115:6 ctrl_1")
	x := 10
	y := source()
	z := 30
	r := flowPick_ctrl_1(x, y)
	if rt.D() {
		r = flowPick_ctrl_1(x, y, z)
	}
	sink(r)
}

func flowPick_ctrl_2(a, b string, rest ...string) (r string) {rt.P("fixture.go:126:6 flowPick_ctrl_2")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctrl_2() {rt.P("fixture.go:135:6 ctrl_2")
	x := "c10"
	y := sourceString()
	z := "c30"
	r := flowPick_ctrl_2(x, y)
	if rt.D() {
		r = flowPick_ctrl_2(x, y, z)
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_param_result": flow_param_result,
	"flow_variadic_arg": flow_variadic_arg,
	"flow_param_result_string": flow_param_result_string,
	"flow_variadic_arg_string": flow_variadic_arg_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
