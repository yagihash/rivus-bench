package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// recv--call: for each type a flow function and its control, which differs from it in one line.

type boxInt struct{ v int }

func (b boxInt) get() int {rt.P("fixture.go:9:17 boxInt.get")
	return b.v
}

type getterInt interface{ get() int }

func readInt(g getterInt) int {rt.P("fixture.go:15:6 readInt")
	return g.get()
}

func flow_int() {rt.P("fixture.go:19:6 flow_int")
	a := boxInt{v: source()}
	b := boxInt{v: 20}
	_, _ = a, b
	sink(readInt(a))
}

func ctrl_int() {rt.P("fixture.go:26:6 ctrl_int")
	a := boxInt{v: source()}
	b := boxInt{v: 20}
	_, _ = a, b
	sink(readInt(b))
}

type boxString struct{ v string }

func (b boxString) get() string {rt.P("fixture.go:35:20 boxString.get")
	return b.v
}

type getterString interface{ get() string }

func readString(g getterString) string {rt.P("fixture.go:41:6 readString")
	return g.get()
}

func flow_string() {rt.P("fixture.go:45:6 flow_string")
	a := boxString{v: sourceString()}
	b := boxString{v: "c20"}
	_, _ = a, b
	sinkString(readString(a))
}

func ctrl_string() {rt.P("fixture.go:52:6 ctrl_string")
	a := boxString{v: sourceString()}
	b := boxString{v: "c20"}
	_, _ = a, b
	sinkString(readString(b))
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
