package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// index--write-local: for each type a flow function and its control, which differs from it in one line.

type itmInt struct{ a, b int }

func putInt(e *itmInt, v int) {rt.P("fixture.go:9:6 putInt")
	e.a = v
}

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	xs := []itmInt{{a: 30, b: 20}, {a: 30, b: 20}}
	e := &xs[0]
	putInt(e, source())
	sink(xs[0].a)
}

func ctrl_int() {rt.P("fixture.go:20:6 ctrl_int")
	xs := []itmInt{{a: 30, b: 20}, {a: 30, b: 20}}
	e := &xs[0]
	putInt(e, source())
	sink(xs[1].a)
}

type itmString struct{ a, b string }

func putString(e *itmString, v string) {rt.P("fixture.go:29:6 putString")
	e.a = v
}

func flow_string() {rt.P("fixture.go:33:6 flow_string")
	xs := []itmString{{a: "c30", b: "c20"}, {a: "c30", b: "c20"}}
	e := &xs[0]
	putString(e, sourceString())
	sinkString(xs[0].a)
}

func ctrl_string() {rt.P("fixture.go:40:6 ctrl_string")
	xs := []itmString{{a: "c30", b: "c20"}, {a: "c30", b: "c20"}}
	e := &xs[0]
	putString(e, sourceString())
	sinkString(xs[1].a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
