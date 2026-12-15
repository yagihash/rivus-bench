package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// combo--elem-field-cap-field: for each type a flow function and its control, which differs from it in one line.

type cvInt struct{ a, b int }

type holdInt struct{ f func() int }

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	c := cvInt{a: source(), b: 20}
	hs := []holdInt{{f: func() int {rt.P("fixture.go:13:22 func-lit")
		return c.a
	}}}
	sink(hs[0].f())
}

func ctrl_int() {rt.P("fixture.go:19:6 ctrl_int")
	c := cvInt{a: source(), b: 20}
	hs := []holdInt{{f: func() int {rt.P("fixture.go:21:22 func-lit")
		return c.b
	}}}
	sink(hs[0].f())
}

type cvString struct{ a, b string }

type holdString struct{ f func() string }

func flow_string() {rt.P("fixture.go:31:6 flow_string")
	c := cvString{a: sourceString(), b: "c20"}
	hs := []holdString{{f: func() string {rt.P("fixture.go:33:25 func-lit")
		return c.a
	}}}
	sinkString(hs[0].f())
}

func ctrl_string() {rt.P("fixture.go:39:6 ctrl_string")
	c := cvString{a: sourceString(), b: "c20"}
	hs := []holdString{{f: func() string {rt.P("fixture.go:41:25 func-lit")
		return c.b
	}}}
	sinkString(hs[0].f())
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
