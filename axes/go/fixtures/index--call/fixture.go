package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// index--call: for each type a flow function and its control, which differs from it in one line.

func atInt(xs []int, i int) int {rt.P("fixture.go:7:6 atInt")
	return xs[i]
}

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	xs := []int{source(), 20}
	sink(atInt(xs, 0))
}

func ctrl_int() {rt.P("fixture.go:16:6 ctrl_int")
	xs := []int{source(), 20}
	sink(atInt(xs, 1))
}

func atString(xs []string, i int) string {rt.P("fixture.go:21:6 atString")
	return xs[i]
}

func flow_string() {rt.P("fixture.go:25:6 flow_string")
	xs := []string{sourceString(), "c20"}
	sinkString(atString(xs, 0))
}

func ctrl_string() {rt.P("fixture.go:30:6 ctrl_string")
	xs := []string{sourceString(), "c20"}
	sinkString(atString(xs, 1))
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
