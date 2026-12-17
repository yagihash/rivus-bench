package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// field--nest-struct-lit: for each type a flow function and its control, which differs from it in one line.

type ninInt struct{ b int }

type noutInt struct{ a int; inner ninInt }

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	xs := []noutInt{{a: source(), inner: ninInt{b: 20}}}
	sink(xs[0].a)
}

func ctrl_int() {rt.P("fixture.go:16:6 ctrl_int")
	xs := []noutInt{{a: source(), inner: ninInt{b: 20}}}
	sink(xs[0].inner.b)
}

type ninString struct{ b string }

type noutString struct{ a string; inner ninString }

func flow_string() {rt.P("fixture.go:25:6 flow_string")
	xs := []noutString{{a: sourceString(), inner: ninString{b: "c20"}}}
	sinkString(xs[0].a)
}

func ctrl_string() {rt.P("fixture.go:30:6 ctrl_string")
	xs := []noutString{{a: sourceString(), inner: ninString{b: "c20"}}}
	sinkString(xs[0].inner.b)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
