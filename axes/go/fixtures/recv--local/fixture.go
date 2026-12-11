package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// recv--local: for each type a flow function and its control, which differs from it in one line.

type boxInt struct{ v int }

func (b *boxInt) set(v int) {rt.P("fixture.go:9:18 boxInt.set")
	b.v = v
}

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	var a, b boxInt
	a.set(source())
	b.set(20)
	sink(a.v)
}

func ctrl_int() {rt.P("fixture.go:20:6 ctrl_int")
	var a, b boxInt
	a.set(source())
	b.set(20)
	sink(b.v)
}

type boxString struct{ v string }

func (b *boxString) set(v string) {rt.P("fixture.go:29:21 boxString.set")
	b.v = v
}

func flow_string() {rt.P("fixture.go:33:6 flow_string")
	var a, b boxString
	a.set(sourceString())
	b.set("c20")
	sinkString(a.v)
}

func ctrl_string() {rt.P("fixture.go:40:6 ctrl_string")
	var a, b boxString
	a.set(sourceString())
	b.set("c20")
	sinkString(b.v)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
