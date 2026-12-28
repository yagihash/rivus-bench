package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// index--put-local: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	v := source()
	m := map[string]int{}
	m["a"] = v
	m["b"] = 20
	sink(m["a"])
}

func ctrl_int() {rt.P("fixture.go:15:6 ctrl_int")
	v := source()
	m := map[string]int{}
	m["a"] = v
	m["b"] = 20
	sink(m["b"])
}

func flow_string() {rt.P("fixture.go:23:6 flow_string")
	v := sourceString()
	m := map[string]string{}
	m["a"] = v
	m["b"] = "c20"
	sinkString(m["a"])
}

func ctrl_string() {rt.P("fixture.go:31:6 ctrl_string")
	v := sourceString()
	m := map[string]string{}
	m["a"] = v
	m["b"] = "c20"
	sinkString(m["b"])
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
