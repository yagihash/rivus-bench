package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// depth--elel-3: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	xs := []map[string][]int{{"k": make([]int, 2)}}
	xs[0]["k"][0] = source()
	xs[0]["k"][1] = 20
	sink(xs[0]["k"][0])
}

func ctrl_int() {rt.P("fixture.go:14:6 ctrl_int")
	xs := []map[string][]int{{"k": make([]int, 2)}}
	xs[0]["k"][0] = source()
	xs[0]["k"][1] = 20
	sink(xs[0]["k"][1])
}

func flow_string() {rt.P("fixture.go:21:6 flow_string")
	xs := []map[string][]string{{"k": make([]string, 2)}}
	xs[0]["k"][0] = sourceString()
	xs[0]["k"][1] = "c20"
	sinkString(xs[0]["k"][0])
}

func ctrl_string() {rt.P("fixture.go:28:6 ctrl_string")
	xs := []map[string][]string{{"k": make([]string, 2)}}
	xs[0]["k"][0] = sourceString()
	xs[0]["k"][1] = "c20"
	sinkString(xs[0]["k"][1])
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
