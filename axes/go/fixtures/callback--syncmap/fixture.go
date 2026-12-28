package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// callback--syncmap: for each type a flow function and its control, which differs from it in one line.

type objInt struct{ a int }

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	var m sync.Map
	m.Store(20, &objInt{a: source()})
	m.Range(func(k, v any) bool {rt.P("fixture.go:16:10 func-lit")
		sink(v.(*objInt).a)
		return true
	})
}

func ctrl_int() {rt.P("fixture.go:22:6 ctrl_int")
	var m sync.Map
	m.Store(source(), &objInt{a: 20})
	m.Range(func(k, v any) bool {rt.P("fixture.go:25:10 func-lit")
		sink(v.(*objInt).a)
		return true
	})
}

type objString struct{ a string }

func flow_string() {rt.P("fixture.go:33:6 flow_string")
	var m sync.Map
	m.Store("c20", &objString{a: sourceString()})
	m.Range(func(k, v any) bool {rt.P("fixture.go:36:10 func-lit")
		sinkString(v.(*objString).a)
		return true
	})
}

func ctrl_string() {rt.P("fixture.go:42:6 ctrl_string")
	var m sync.Map
	m.Store(sourceString(), &objString{a: "c20"})
	m.Range(func(k, v any) bool {rt.P("fixture.go:45:10 func-lit")
		sinkString(v.(*objString).a)
		return true
	})
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
