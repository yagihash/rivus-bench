package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// recv--static: for each type a flow function and its control, which differs from it in one line.

type boxInt struct{ v int }

func (b boxInt) get() int {rt.P("fixture.go:9:17 boxInt.get")
	return b.v
}

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	a := boxInt{v: source()}
	b := boxInt{v: 20}
	_, _ = a, b
	sink(a.get())
}

func ctrl_int() {rt.P("fixture.go:20:6 ctrl_int")
	a := boxInt{v: source()}
	b := boxInt{v: 20}
	_, _ = a, b
	sink(b.get())
}

type boxString struct{ v string }

func (b boxString) get() string {rt.P("fixture.go:29:20 boxString.get")
	return b.v
}

func flow_string() {rt.P("fixture.go:33:6 flow_string")
	a := boxString{v: sourceString()}
	b := boxString{v: "c20"}
	_, _ = a, b
	sinkString(a.get())
}

func ctrl_string() {rt.P("fixture.go:40:6 ctrl_string")
	a := boxString{v: sourceString()}
	b := boxString{v: "c20"}
	_, _ = a, b
	sinkString(b.get())
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
