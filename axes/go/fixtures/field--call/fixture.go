package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// field--call: for each type a flow function and its control, which differs from it in one line.

type pairInt struct{ a, b int }

func firstInt(p pairInt) int {rt.P("fixture.go:9:6 firstInt")
	return p.a
}

func secondInt(p pairInt) int {rt.P("fixture.go:13:6 secondInt")
	return p.b
}

func flow_int() {rt.P("fixture.go:17:6 flow_int")
	p := pairInt{a: source(), b: 20}
	sink(firstInt(p))
}

func ctrl_int() {rt.P("fixture.go:22:6 ctrl_int")
	p := pairInt{a: source(), b: 20}
	sink(secondInt(p))
}

type pairString struct{ a, b string }

func firstString(p pairString) string {rt.P("fixture.go:29:6 firstString")
	return p.a
}

func secondString(p pairString) string {rt.P("fixture.go:33:6 secondString")
	return p.b
}

func flow_string() {rt.P("fixture.go:37:6 flow_string")
	p := pairString{a: sourceString(), b: "c20"}
	sinkString(firstString(p))
}

func ctrl_string() {rt.P("fixture.go:42:6 ctrl_string")
	p := pairString{a: sourceString(), b: "c20"}
	sinkString(secondString(p))
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
