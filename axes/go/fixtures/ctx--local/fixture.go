package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// ctx--local: for each type a flow function and its control, which differs from it in one line.

type requestInt struct{ v int }

func flow_int() {rt.P("fixture.go:9:6 flow_int")
	a := requestInt{v: source()}
	b := requestInt{v: 20}
	_, _ = a, b
	sink(a.v)
}

func ctrl_int() {rt.P("fixture.go:16:6 ctrl_int")
	a := requestInt{v: source()}
	b := requestInt{v: 20}
	_, _ = a, b
	sink(b.v)
}

type requestString struct{ v string }

func flow_string() {rt.P("fixture.go:25:6 flow_string")
	a := requestString{v: sourceString()}
	b := requestString{v: "c20"}
	_, _ = a, b
	sinkString(a.v)
}

func ctrl_string() {rt.P("fixture.go:32:6 ctrl_string")
	a := requestString{v: sourceString()}
	b := requestString{v: "c20"}
	_, _ = a, b
	sinkString(b.v)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
