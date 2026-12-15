package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// alias--field: for each type a flow function and its control, which differs from it in one line.

type stInt struct{ a, b int }

func flow_int() {rt.P("fixture.go:9:6 flow_int")
	s := stInt{a: 20, b: 30}
	p := &s.a
	*p = source()
	sink(s.a)
}

func ctrl_int() {rt.P("fixture.go:16:6 ctrl_int")
	s := stInt{a: 20, b: 30}
	p := &s.a
	*p = source()
	sink(s.b)
}

type stString struct{ a, b string }

func flow_string() {rt.P("fixture.go:25:6 flow_string")
	s := stString{a: "c20", b: "c30"}
	p := &s.a
	*p = sourceString()
	sinkString(s.a)
}

func ctrl_string() {rt.P("fixture.go:32:6 ctrl_string")
	s := stString{a: "c20", b: "c30"}
	p := &s.a
	*p = sourceString()
	sinkString(s.b)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
