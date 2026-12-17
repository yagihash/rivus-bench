package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// field--nest-struct-for: for each type a flow function and its control, which differs from it in one line.

type ninInt struct{ b int }

type noutInt struct{ a int; inner ninInt }

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	xs := []noutInt{{a: 20, inner: ninInt{b: source()}}}
	for _, e := range xs {
		sink(e.inner.b)
	}
}

func ctrl_int() {rt.P("fixture.go:18:6 ctrl_int")
	xs := []noutInt{{a: 20, inner: ninInt{b: source()}}}
	for _, e := range xs {
		sink(e.a)
	}
}

type ninString struct{ b string }

type noutString struct{ a string; inner ninString }

func flow_string() {rt.P("fixture.go:29:6 flow_string")
	xs := []noutString{{a: "c20", inner: ninString{b: sourceString()}}}
	for _, e := range xs {
		sinkString(e.inner.b)
	}
}

func ctrl_string() {rt.P("fixture.go:36:6 ctrl_string")
	xs := []noutString{{a: "c20", inner: ninString{b: sourceString()}}}
	for _, e := range xs {
		sinkString(e.a)
	}
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
