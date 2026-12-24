package main

import (
	"example.invalid/rbhostdep/wrapopt"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// options--wrap-unused: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	o, p := wrapopt.WithInt(source()), wrapopt.WithInt(20)
	_, _ = o, p
	c := wrapopt.New(o)
	sink(c.GetInt())
}

func ctrl_int() {rt.P("fixture.go:18:6 ctrl_int")
	o, p := wrapopt.WithInt(source()), wrapopt.WithInt(20)
	_, _ = o, p
	c := wrapopt.New(p)
	sink(c.GetInt())
}

func flow_string() {rt.P("fixture.go:25:6 flow_string")
	o, p := wrapopt.WithString(sourceString()), wrapopt.WithString("c20")
	_, _ = o, p
	c := wrapopt.New(o)
	sinkString(c.GetString())
}

func ctrl_string() {rt.P("fixture.go:32:6 ctrl_string")
	o, p := wrapopt.WithString(sourceString()), wrapopt.WithString("c20")
	_, _ = o, p
	c := wrapopt.New(p)
	sinkString(c.GetString())
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
