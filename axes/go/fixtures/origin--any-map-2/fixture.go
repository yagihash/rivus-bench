package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--any-map-2: for each type a flow function and two controls, each of which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	in := map[string]any{"k": 30}
	in2 := map[string]any{"k": 30}
	s, k := source(), 20
	_, _, _ = in2, s, k
	m := map[string]any{"a": map[string]any{"b": in}}
	m["a"].(map[string]any)["b"].(map[string]any)["k"] = s
	sink(in["k"].(int))
}

func ctrl_int() {rt.P("fixture.go:17:6 ctrl_int")
	in := map[string]any{"k": 30}
	in2 := map[string]any{"k": 30}
	s, k := source(), 20
	_, _, _ = in2, s, k
	m := map[string]any{"a": map[string]any{"b": in}}
	m["a"].(map[string]any)["b"].(map[string]any)["k"] = s
	sink(in2["k"].(int))
}

func ctrl2_int() {rt.P("fixture.go:27:6 ctrl2_int")
	in := map[string]any{"k": 30}
	in2 := map[string]any{"k": 30}
	s, k := source(), 20
	_, _, _ = in2, s, k
	m := map[string]any{"a": map[string]any{"b": in}}
	m["a"].(map[string]any)["b"].(map[string]any)["k"] = k
	sink(in["k"].(int))
}

func flow_string() {rt.P("fixture.go:37:6 flow_string")
	in := map[string]any{"k": "c30"}
	in2 := map[string]any{"k": "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = in2, s, k
	m := map[string]any{"a": map[string]any{"b": in}}
	m["a"].(map[string]any)["b"].(map[string]any)["k"] = s
	sinkString(in["k"].(string))
}

func ctrl_string() {rt.P("fixture.go:47:6 ctrl_string")
	in := map[string]any{"k": "c30"}
	in2 := map[string]any{"k": "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = in2, s, k
	m := map[string]any{"a": map[string]any{"b": in}}
	m["a"].(map[string]any)["b"].(map[string]any)["k"] = s
	sinkString(in2["k"].(string))
}

func ctrl2_string() {rt.P("fixture.go:57:6 ctrl2_string")
	in := map[string]any{"k": "c30"}
	in2 := map[string]any{"k": "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = in2, s, k
	m := map[string]any{"a": map[string]any{"b": in}}
	m["a"].(map[string]any)["b"].(map[string]any)["k"] = k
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
