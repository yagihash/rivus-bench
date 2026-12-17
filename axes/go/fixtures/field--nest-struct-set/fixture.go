package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// field--nest-struct-set: for each type a flow function and its control, which differs from it in one line.

type ninInt struct{ b int }

type noutInt struct{ a int; inner ninInt }

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	xs := make([]noutInt, 1)
	xs[0].inner.b = source()
	xs[0].a = 20
	sink(xs[0].inner.b)
}

func ctrl_int() {rt.P("fixture.go:18:6 ctrl_int")
	xs := make([]noutInt, 1)
	xs[0].inner.b = source()
	xs[0].a = 20
	sink(xs[0].a)
}

type ninString struct{ b string }

type noutString struct{ a string; inner ninString }

func flow_string() {rt.P("fixture.go:29:6 flow_string")
	xs := make([]noutString, 1)
	xs[0].inner.b = sourceString()
	xs[0].a = "c20"
	sinkString(xs[0].inner.b)
}

func ctrl_string() {rt.P("fixture.go:36:6 ctrl_string")
	xs := make([]noutString, 1)
	xs[0].inner.b = sourceString()
	xs[0].a = "c20"
	sinkString(xs[0].a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
