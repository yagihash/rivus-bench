package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// field--wrap-option-call: for each type a flow function and its control, which differs from it in one line.

type itmInt struct{ a, b int }

func getInt(xs []itmInt, i int) (itmInt, bool) {rt.P("fixture.go:9:6 getInt")
	if i < len(xs) {
		return xs[i], true
	}
	var z itmInt
	return z, false
}

func flow_int() {rt.P("fixture.go:17:6 flow_int")
	xs := []itmInt{{a: source(), b: 20}}
	if e, ok := getInt(xs, 0); ok {
		sink(e.a)
	}
}

func ctrl_int() {rt.P("fixture.go:24:6 ctrl_int")
	xs := []itmInt{{a: source(), b: 20}}
	if e, ok := getInt(xs, 0); ok {
		sink(e.b)
	}
}

type itmString struct{ a, b string }

func getString(xs []itmString, i int) (itmString, bool) {rt.P("fixture.go:33:6 getString")
	if i < len(xs) {
		return xs[i], true
	}
	var z itmString
	return z, false
}

func flow_string() {rt.P("fixture.go:41:6 flow_string")
	xs := []itmString{{a: sourceString(), b: "c20"}}
	if e, ok := getString(xs, 0); ok {
		sinkString(e.a)
	}
}

func ctrl_string() {rt.P("fixture.go:48:6 ctrl_string")
	xs := []itmString{{a: sourceString(), b: "c20"}}
	if e, ok := getString(xs, 0); ok {
		sinkString(e.b)
	}
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
