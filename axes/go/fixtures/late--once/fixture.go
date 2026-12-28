package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// late--once: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	s, t := 20, 20
	_ = t
	f := sync.OnceFunc(func() {rt.P("fixture.go:14:21 func-lit")
		sink(s)
	})
	s = source()
	f()
}

func ctrl_int() {rt.P("fixture.go:21:6 ctrl_int")
	s, t := 20, 20
	_ = t
	f := sync.OnceFunc(func() {rt.P("fixture.go:24:21 func-lit")
		sink(s)
	})
	t = source()
	f()
}

func flow_string() {rt.P("fixture.go:31:6 flow_string")
	s, t := "c20", "c20"
	_ = t
	f := sync.OnceFunc(func() {rt.P("fixture.go:34:21 func-lit")
		sinkString(s)
	})
	s = sourceString()
	f()
}

func ctrl_string() {rt.P("fixture.go:41:6 ctrl_string")
	s, t := "c20", "c20"
	_ = t
	f := sync.OnceFunc(func() {rt.P("fixture.go:44:21 func-lit")
		sinkString(s)
	})
	t = sourceString()
	f()
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
