package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// index--put-values: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	m := map[string]int{}
	n := map[string]int{}
	m["a"] = source()
	n["a"] = 20
	for _, x := range m {
		sink(x)
	}
}

func ctrl_int() {rt.P("fixture.go:17:6 ctrl_int")
	m := map[string]int{}
	n := map[string]int{}
	m["a"] = source()
	n["a"] = 20
	for _, x := range n {
		sink(x)
	}
}

func flow_string() {rt.P("fixture.go:27:6 flow_string")
	m := map[string]string{}
	n := map[string]string{}
	m["a"] = sourceString()
	n["a"] = "c20"
	for _, x := range m {
		sinkString(x)
	}
}

func ctrl_string() {rt.P("fixture.go:37:6 ctrl_string")
	m := map[string]string{}
	n := map[string]string{}
	m["a"] = sourceString()
	n["a"] = "c20"
	for _, x := range n {
		sinkString(x)
	}
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
