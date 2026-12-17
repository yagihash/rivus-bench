package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// field--async-later: for each type a flow function and its control, which differs from it in one line.

type itmInt struct{ v int }

type bagInt struct {
	items []itmInt
	n int
}

func flow_int() {rt.P("fixture.go:14:6 flow_int")
	a := itmInt{v: source()}
	b := bagInt{items: []itmInt{{v: 20}}, n: 30}
	mk := func(a itmInt, b bagInt) func() {rt.P("fixture.go:17:8 func-lit")
		return func() {rt.P("fixture.go:18:10 func-lit")
			sink(a.v)
		}
	}
	run := mk(a, b)
	run()
}

func ctrl_int() {rt.P("fixture.go:26:6 ctrl_int")
	a := itmInt{v: source()}
	b := bagInt{items: []itmInt{{v: 20}}, n: 30}
	mk := func(a itmInt, b bagInt) func() {rt.P("fixture.go:29:8 func-lit")
		return func() {rt.P("fixture.go:30:10 func-lit")
			sink(b.items[0].v)
		}
	}
	run := mk(a, b)
	run()
}

type itmString struct{ v string }

type bagString struct {
	items []itmString
	n string
}

func flow_string() {rt.P("fixture.go:45:6 flow_string")
	a := itmString{v: sourceString()}
	b := bagString{items: []itmString{{v: "c20"}}, n: "c30"}
	mk := func(a itmString, b bagString) func() {rt.P("fixture.go:48:8 func-lit")
		return func() {rt.P("fixture.go:49:10 func-lit")
			sinkString(a.v)
		}
	}
	run := mk(a, b)
	run()
}

func ctrl_string() {rt.P("fixture.go:57:6 ctrl_string")
	a := itmString{v: sourceString()}
	b := bagString{items: []itmString{{v: "c20"}}, n: "c30"}
	mk := func(a itmString, b bagString) func() {rt.P("fixture.go:60:8 func-lit")
		return func() {rt.P("fixture.go:61:10 func-lit")
			sinkString(b.items[0].v)
		}
	}
	run := mk(a, b)
	run()
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
