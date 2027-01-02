package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--any-map-loop: for each type a flow function and two controls, each of which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	in := map[string]any{"k": 30}
	in2 := map[string]any{"k": 30}
	s, k := source(), 20
	_, _, _ = in2, s, k
	m := map[string]any{"a": map[string]any{"b": in}}
	x := m
	for _, key := range []string{"a", "b"} {
		x = x[key].(map[string]any)
	}
	x["k"] = s
	sink(in["k"].(int))
}

func ctrl_int() {rt.P("fixture.go:21:6 ctrl_int")
	in := map[string]any{"k": 30}
	in2 := map[string]any{"k": 30}
	s, k := source(), 20
	_, _, _ = in2, s, k
	m := map[string]any{"a": map[string]any{"b": in}}
	x := m
	for _, key := range []string{"a", "b"} {
		x = x[key].(map[string]any)
	}
	x["k"] = s
	sink(in2["k"].(int))
}

func ctrl2_int() {rt.P("fixture.go:35:6 ctrl2_int")
	in := map[string]any{"k": 30}
	in2 := map[string]any{"k": 30}
	s, k := source(), 20
	_, _, _ = in2, s, k
	m := map[string]any{"a": map[string]any{"b": in}}
	x := m
	for _, key := range []string{"a", "b"} {
		x = x[key].(map[string]any)
	}
	x["k"] = k
	sink(in["k"].(int))
}

func flow_string() {rt.P("fixture.go:49:6 flow_string")
	in := map[string]any{"k": "c30"}
	in2 := map[string]any{"k": "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = in2, s, k
	m := map[string]any{"a": map[string]any{"b": in}}
	x := m
	for _, key := range []string{"a", "b"} {
		x = x[key].(map[string]any)
	}
	x["k"] = s
	sinkString(in["k"].(string))
}

func ctrl_string() {rt.P("fixture.go:63:6 ctrl_string")
	in := map[string]any{"k": "c30"}
	in2 := map[string]any{"k": "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = in2, s, k
	m := map[string]any{"a": map[string]any{"b": in}}
	x := m
	for _, key := range []string{"a", "b"} {
		x = x[key].(map[string]any)
	}
	x["k"] = s
	sinkString(in2["k"].(string))
}

func ctrl2_string() {rt.P("fixture.go:77:6 ctrl2_string")
	in := map[string]any{"k": "c30"}
	in2 := map[string]any{"k": "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = in2, s, k
	m := map[string]any{"a": map[string]any{"b": in}}
	x := m
	for _, key := range []string{"a", "b"} {
		x = x[key].(map[string]any)
	}
	x["k"] = k
	sinkString(in["k"].(string))
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
