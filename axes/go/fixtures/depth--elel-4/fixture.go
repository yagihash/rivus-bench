package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// depth--elel-4: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	m := map[string][]map[string][]int{"k": {{"a": make([]int, 2)}}}
	m["k"][0]["a"][0] = source()
	m["k"][0]["a"][1] = 20
	sink(m["k"][0]["a"][0])
}

func ctrl_int() {rt.P("fixture.go:14:6 ctrl_int")
	m := map[string][]map[string][]int{"k": {{"a": make([]int, 2)}}}
	m["k"][0]["a"][0] = source()
	m["k"][0]["a"][1] = 20
	sink(m["k"][0]["a"][1])
}

func flow_string() {rt.P("fixture.go:21:6 flow_string")
	m := map[string][]map[string][]string{"k": {{"a": make([]string, 2)}}}
	m["k"][0]["a"][0] = sourceString()
	m["k"][0]["a"][1] = "c20"
	sinkString(m["k"][0]["a"][0])
}

func ctrl_string() {rt.P("fixture.go:28:6 ctrl_string")
	m := map[string][]map[string][]string{"k": {{"a": make([]string, 2)}}}
	m["k"][0]["a"][0] = sourceString()
	m["k"][0]["a"][1] = "c20"
	sinkString(m["k"][0]["a"][1])
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
