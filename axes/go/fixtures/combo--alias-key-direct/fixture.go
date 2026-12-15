package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// combo--alias-key-direct: for each type a flow function and its control, which differs from it in one line.

type stInt struct{ f int }

func flow_int() {rt.P("fixture.go:9:6 flow_int")
	m := map[string]*stInt{"j": {f: 30}, "k": {f: 30}}
	m["j"].f = source()
	sink(m["j"].f)
}

func ctrl_int() {rt.P("fixture.go:15:6 ctrl_int")
	m := map[string]*stInt{"j": {f: 30}, "k": {f: 30}}
	m["j"].f = source()
	sink(m["k"].f)
}

type stString struct{ f string }

func flow_string() {rt.P("fixture.go:23:6 flow_string")
	m := map[string]*stString{"j": {f: "c30"}, "k": {f: "c30"}}
	m["j"].f = sourceString()
	sinkString(m["j"].f)
}

func ctrl_string() {rt.P("fixture.go:29:6 ctrl_string")
	m := map[string]*stString{"j": {f: "c30"}, "k": {f: "c30"}}
	m["j"].f = sourceString()
	sinkString(m["k"].f)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
