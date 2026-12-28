package main

import (
	"slices"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// callback--slice-pred: for each type a flow function and its control, which differs from it in one line.

type objInt struct{ a int }

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	l := []objInt{{a: source()}}
	m := []objInt{{a: 20}}
	_, _ = l, m
	_ = slices.ContainsFunc(l, func(o objInt) bool {rt.P("fixture.go:17:29 func-lit")
		sink(o.a)
		return false
	})
}

func ctrl_int() {rt.P("fixture.go:23:6 ctrl_int")
	l := []objInt{{a: source()}}
	m := []objInt{{a: 20}}
	_, _ = l, m
	_ = slices.ContainsFunc(m, func(o objInt) bool {rt.P("fixture.go:27:29 func-lit")
		sink(o.a)
		return false
	})
}

type objString struct{ a string }

func flow_string() {rt.P("fixture.go:35:6 flow_string")
	l := []objString{{a: sourceString()}}
	m := []objString{{a: "c20"}}
	_, _ = l, m
	_ = slices.ContainsFunc(l, func(o objString) bool {rt.P("fixture.go:39:29 func-lit")
		sinkString(o.a)
		return false
	})
}

func ctrl_string() {rt.P("fixture.go:45:6 ctrl_string")
	l := []objString{{a: sourceString()}}
	m := []objString{{a: "c20"}}
	_, _ = l, m
	_ = slices.ContainsFunc(m, func(o objString) bool {rt.P("fixture.go:49:29 func-lit")
		sinkString(o.a)
		return false
	})
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
