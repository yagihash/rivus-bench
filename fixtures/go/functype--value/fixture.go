package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func inc(n int) int {rt.P("fixture.go:5:6 inc")
	rt.T(10)
	return n + 1
}

func dbl(n int) int {rt.P("fixture.go:10:6 dbl")
	rt.T(20)
	return n * 2
}

// f holds one of two functions, chosen by a decision; the call f(1) reaches that one.
func fixture() {rt.P("fixture.go:16:6 fixture")
	rt.T(1)
	var f func(int) int
	if rt.D() {
		f = inc
	} else {
		f = dbl
	}
	rt.T(2)
	n := f(1)
	_ = n
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_value_call_keep(n int) int {rt.P("fixture.go:32:6 flow_value_call_keep")
	return n
}

func flow_value_call() {rt.P("fixture.go:36:6 flow_value_call")
	x := source()
	u := 20
	_ = u
	f := flow_value_call_keep
	r := f(x)
	sink(r)
}

func flow_value_call_string_keep(n string) string {rt.P("fixture.go:45:6 flow_value_call_string_keep")
	return n
}

func flow_value_call_string() {rt.P("fixture.go:49:6 flow_value_call_string")
	x := sourceString()
	u := "c20"
	_ = u
	f := flow_value_call_string_keep
	r := f(x)
	sinkString(r)
}

func ctrl_1_keep(n int) int {rt.P("fixture.go:58:6 ctrl_1_keep")
	return n
}

func ctrl_1() {rt.P("fixture.go:62:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	f := ctrl_1_keep
	r := f(x)
	sink(r)
}

func ctrl_2_keep(n string) string {rt.P("fixture.go:71:6 ctrl_2_keep")
	return n
}

func ctrl_2() {rt.P("fixture.go:75:6 ctrl_2")
	x := "c10"
	u := sourceString()
	_ = u
	f := ctrl_2_keep
	r := f(x)
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_value_call": flow_value_call,
	"flow_value_call_string": flow_value_call_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
