package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// combo--inst-field: for each type a flow function and its control, which differs from it in one line.

type stInt struct{ f int }

func flow_int() {rt.P("fixture.go:9:6 flow_int")
	var a, b stInt
	a.f = source()
	b.f = 20
	sink(a.f)
}

func ctrl_int() {rt.P("fixture.go:16:6 ctrl_int")
	var a, b stInt
	a.f = source()
	b.f = 20
	sink(b.f)
}

type stString struct{ f string }

func flow_string() {rt.P("fixture.go:25:6 flow_string")
	var a, b stString
	a.f = sourceString()
	b.f = "c20"
	sinkString(a.f)
}

func ctrl_string() {rt.P("fixture.go:32:6 ctrl_string")
	var a, b stString
	a.f = sourceString()
	b.f = "c20"
	sinkString(b.f)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
