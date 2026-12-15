package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// combo--alias-key-values: for each type a flow function and its control, which differs from it in one line.

type stInt struct{ f int }

func flow_int() {rt.P("fixture.go:9:6 flow_int")
	s := source()
	c := 20
	_, _ = s, c
	m := map[string]*stInt{"j": {f: 30}, "k": {f: 30}}
	for _, p := range m {
		p.f = s
	}
	sink(m["k"].f)
}

func ctrl_int() {rt.P("fixture.go:20:6 ctrl_int")
	s := source()
	c := 20
	_, _ = s, c
	m := map[string]*stInt{"j": {f: 30}, "k": {f: 30}}
	for _, p := range m {
		p.f = c
	}
	sink(m["k"].f)
}

type stString struct{ f string }

func flow_string() {rt.P("fixture.go:33:6 flow_string")
	s := sourceString()
	c := "c20"
	_, _ = s, c
	m := map[string]*stString{"j": {f: "c30"}, "k": {f: "c30"}}
	for _, p := range m {
		p.f = s
	}
	sinkString(m["k"].f)
}

func ctrl_string() {rt.P("fixture.go:44:6 ctrl_string")
	s := sourceString()
	c := "c20"
	_, _ = s, c
	m := map[string]*stString{"j": {f: "c30"}, "k": {f: "c30"}}
	for _, p := range m {
		p.f = c
	}
	sinkString(m["k"].f)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
