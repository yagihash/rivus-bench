package main

import (
	"maps"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// callback--mapval: for each type a flow function and its control, which differs from it in one line.

type objInt struct{ a int }

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	m := map[int]objInt{20: {a: source()}}
	maps.DeleteFunc(m, func(k int, o objInt) bool {rt.P("fixture.go:15:21 func-lit")
		sink(o.a)
		return false
	})
}

func ctrl_int() {rt.P("fixture.go:21:6 ctrl_int")
	m := map[int]objInt{source(): {a: 20}}
	maps.DeleteFunc(m, func(k int, o objInt) bool {rt.P("fixture.go:23:21 func-lit")
		sink(o.a)
		return false
	})
}

type objString struct{ a string }

func flow_string() {rt.P("fixture.go:31:6 flow_string")
	m := map[string]objString{"c20": {a: sourceString()}}
	maps.DeleteFunc(m, func(k string, o objString) bool {rt.P("fixture.go:33:21 func-lit")
		sinkString(o.a)
		return false
	})
}

func ctrl_string() {rt.P("fixture.go:39:6 ctrl_string")
	m := map[string]objString{sourceString(): {a: "c20"}}
	maps.DeleteFunc(m, func(k string, o objString) bool {rt.P("fixture.go:41:21 func-lit")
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
