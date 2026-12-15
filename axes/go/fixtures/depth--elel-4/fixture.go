package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// depth--elel-4: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	xs := []map[string]int{{}, {}}
	xs[0]["a"] = source()
	xs[0]["b"] = 20
	sink(xs[0]["a"])
}

func ctrl_int() {rt.P("fixture.go:14:6 ctrl_int")
	xs := []map[string]int{{}, {}}
	xs[0]["a"] = source()
	xs[0]["b"] = 20
	sink(xs[0]["b"])
}

func flow_string() {rt.P("fixture.go:21:6 flow_string")
	xs := []map[string]string{{}, {}}
	xs[0]["a"] = sourceString()
	xs[0]["b"] = "c20"
	sinkString(xs[0]["a"])
}

func ctrl_string() {rt.P("fixture.go:28:6 ctrl_string")
	xs := []map[string]string{{}, {}}
	xs[0]["a"] = sourceString()
	xs[0]["b"] = "c20"
	sinkString(xs[0]["b"])
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
