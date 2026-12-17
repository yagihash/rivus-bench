package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// index--write-method: for each type a flow function and its control, which differs from it in one line.

type itmInt struct{ a, b int }

func (e *itmInt) set(v int) {rt.P("fixture.go:9:18 itmInt.set")
	e.a = v
}

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	xs := []itmInt{{a: 30, b: 20}, {a: 30, b: 20}}
	xs[0].set(source())
	sink(xs[0].a)
}

func ctrl_int() {rt.P("fixture.go:19:6 ctrl_int")
	xs := []itmInt{{a: 30, b: 20}, {a: 30, b: 20}}
	xs[0].set(source())
	sink(xs[1].a)
}

type itmString struct{ a, b string }

func (e *itmString) set(v string) {rt.P("fixture.go:27:21 itmString.set")
	e.a = v
}

func flow_string() {rt.P("fixture.go:31:6 flow_string")
	xs := []itmString{{a: "c30", b: "c20"}, {a: "c30", b: "c20"}}
	xs[0].set(sourceString())
	sinkString(xs[0].a)
}

func ctrl_string() {rt.P("fixture.go:37:6 ctrl_string")
	xs := []itmString{{a: "c30", b: "c20"}, {a: "c30", b: "c20"}}
	xs[0].set(sourceString())
	sinkString(xs[1].a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
