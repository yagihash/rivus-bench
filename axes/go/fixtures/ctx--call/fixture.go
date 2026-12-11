package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// ctx--call: for each type a flow function and its control, which differs from it in one line.

type requestInt struct{ v int }

func valueOfInt(r requestInt) int {rt.P("fixture.go:9:6 valueOfInt")
	return r.v
}

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	a := requestInt{v: source()}
	b := requestInt{v: 20}
	_, _ = a, b
	sink(valueOfInt(a))
}

func ctrl_int() {rt.P("fixture.go:20:6 ctrl_int")
	a := requestInt{v: source()}
	b := requestInt{v: 20}
	_, _ = a, b
	sink(valueOfInt(b))
}

type requestString struct{ v string }

func valueOfString(r requestString) string {rt.P("fixture.go:29:6 valueOfString")
	return r.v
}

func flow_string() {rt.P("fixture.go:33:6 flow_string")
	a := requestString{v: sourceString()}
	b := requestString{v: "c20"}
	_, _ = a, b
	sinkString(valueOfString(a))
}

func ctrl_string() {rt.P("fixture.go:40:6 ctrl_string")
	a := requestString{v: sourceString()}
	b := requestString{v: "c20"}
	_, _ = a, b
	sinkString(valueOfString(b))
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
