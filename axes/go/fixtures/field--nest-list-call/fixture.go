package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// field--nest-list-call: for each type a flow function and its control, which differs from it in one line.

type holdInt struct {
	a  int
	vs []int
}

func rdInt(h holdInt) int {rt.P("fixture.go:12:6 rdInt")
	return h.vs[0]
}

func flow_int() {rt.P("fixture.go:16:6 flow_int")
	xs := []holdInt{{a: 20, vs: []int{source(), 30}}}
	sink(rdInt(xs[0]))
}

func ctrl_int() {rt.P("fixture.go:21:6 ctrl_int")
	xs := []holdInt{{a: source(), vs: []int{20, 30}}}
	sink(rdInt(xs[0]))
}

type holdString struct {
	a  string
	vs []string
}

func rdString(h holdString) string {rt.P("fixture.go:31:6 rdString")
	return h.vs[0]
}

func flow_string() {rt.P("fixture.go:35:6 flow_string")
	xs := []holdString{{a: "c20", vs: []string{sourceString(), "c30"}}}
	sinkString(rdString(xs[0]))
}

func ctrl_string() {rt.P("fixture.go:40:6 ctrl_string")
	xs := []holdString{{a: sourceString(), vs: []string{"c20", "c30"}}}
	sinkString(rdString(xs[0]))
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
