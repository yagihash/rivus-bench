package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// lookup--scan: for each type a flow function and its control, which differs from it in one line.

type entInt struct {
	key string
	v   int
}

func flow_int() {rt.P("fixture.go:12:6 flow_int")
	es := []entInt{{"a", source()}, {"b", 20}}
	out := 30
	for _, e := range es {
		if e.key == "a" {
			out = e.v
		}
	}
	sink(out)
}

func ctrl_int() {rt.P("fixture.go:23:6 ctrl_int")
	es := []entInt{{"a", source()}, {"b", 20}}
	out := 30
	for _, e := range es {
		if e.key == "b" {
			out = e.v
		}
	}
	sink(out)
}

type entString struct {
	key string
	v   string
}

func flow_string() {rt.P("fixture.go:39:6 flow_string")
	es := []entString{{"a", sourceString()}, {"b", "c20"}}
	out := "c30"
	for _, e := range es {
		if e.key == "a" {
			out = e.v
		}
	}
	sinkString(out)
}

func ctrl_string() {rt.P("fixture.go:50:6 ctrl_string")
	es := []entString{{"a", sourceString()}, {"b", "c20"}}
	out := "c30"
	for _, e := range es {
		if e.key == "b" {
			out = e.v
		}
	}
	sinkString(out)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
