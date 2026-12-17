package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// field--nest-list-lit: for each type a flow function and its control, which differs from it in one line.

type holdInt struct {
	a  int
	vs []int
}

func flow_int() {rt.P("fixture.go:12:6 flow_int")
	xs := []holdInt{{a: 20, vs: []int{source(), 30}}}
	sink(xs[0].vs[0])
}

func ctrl_int() {rt.P("fixture.go:17:6 ctrl_int")
	xs := []holdInt{{a: 20, vs: []int{source(), 30}}}
	sink(xs[0].a)
}

type holdString struct {
	a  string
	vs []string
}

func flow_string() {rt.P("fixture.go:27:6 flow_string")
	xs := []holdString{{a: "c20", vs: []string{sourceString(), "c30"}}}
	sinkString(xs[0].vs[0])
}

func ctrl_string() {rt.P("fixture.go:32:6 ctrl_string")
	xs := []holdString{{a: "c20", vs: []string{sourceString(), "c30"}}}
	sinkString(xs[0].a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
