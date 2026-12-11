package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// field--local: for each type a flow function and its control, which differs from it in one line.

type pairInt struct{ a, b int }

func flow_int() {rt.P("fixture.go:9:6 flow_int")
	var p pairInt
	p.a = source()
	p.b = 20
	sink(p.a)
}

func ctrl_int() {rt.P("fixture.go:16:6 ctrl_int")
	var p pairInt
	p.a = source()
	p.b = 20
	sink(p.b)
}

type pairString struct{ a, b string }

func flow_string() {rt.P("fixture.go:25:6 flow_string")
	var p pairString
	p.a = sourceString()
	p.b = "c20"
	sinkString(p.a)
}

func ctrl_string() {rt.P("fixture.go:32:6 ctrl_string")
	var p pairString
	p.a = sourceString()
	p.b = "c20"
	sinkString(p.b)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
