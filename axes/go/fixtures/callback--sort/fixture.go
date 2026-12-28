package main

import (
	"sort"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// callback--sort: for each type a flow function and its control, which differs from it in one line.

type objInt struct{ a int }

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	es := []objInt{{a: 20}, {a: source()}}
	sort.Slice(es, func(i, j int) bool {rt.P("fixture.go:15:17 func-lit")
		sink(es[i].a)
		return false
	})
}

func ctrl_int() {rt.P("fixture.go:21:6 ctrl_int")
	es := []objInt{{a: source()}, {a: 20}}
	sort.Slice(es, func(i, j int) bool {rt.P("fixture.go:23:17 func-lit")
		sink(es[i].a)
		return false
	})
}

type objString struct{ a string }

func flow_string() {rt.P("fixture.go:31:6 flow_string")
	es := []objString{{a: "c20"}, {a: sourceString()}}
	sort.Slice(es, func(i, j int) bool {rt.P("fixture.go:33:17 func-lit")
		sinkString(es[i].a)
		return false
	})
}

func ctrl_string() {rt.P("fixture.go:39:6 ctrl_string")
	es := []objString{{a: sourceString()}, {a: "c20"}}
	sort.Slice(es, func(i, j int) bool {rt.P("fixture.go:41:17 func-lit")
		sinkString(es[i].a)
		return false
	})
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
