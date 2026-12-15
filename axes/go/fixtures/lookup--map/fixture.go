package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// lookup--map: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	m := map[string]int{"a": source(), "b": 20}
	out := 30
	want := "a"
	if v, ok := m[want]; ok {
		out = v
	}
	sink(out)
}

func ctrl_int() {rt.P("fixture.go:17:6 ctrl_int")
	m := map[string]int{"a": source(), "b": 20}
	out := 30
	want := "b"
	if v, ok := m[want]; ok {
		out = v
	}
	sink(out)
}

func flow_string() {rt.P("fixture.go:27:6 flow_string")
	m := map[string]string{"a": sourceString(), "b": "c20"}
	out := "c30"
	want := "a"
	if v, ok := m[want]; ok {
		out = v
	}
	sinkString(out)
}

func ctrl_string() {rt.P("fixture.go:37:6 ctrl_string")
	m := map[string]string{"a": sourceString(), "b": "c20"}
	out := "c30"
	want := "b"
	if v, ok := m[want]; ok {
		out = v
	}
	sinkString(out)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
