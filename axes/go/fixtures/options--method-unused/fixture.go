package main

import (
	"example.invalid/rbhostdep/methodopt"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// options--method-unused: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	o, p := methodopt.WithInt(source()), methodopt.WithInt(20)
	_, _ = o, p
	c := methodopt.New(o)
	sink(c.GetInt())
}

func ctrl_int() {rt.P("fixture.go:18:6 ctrl_int")
	o, p := methodopt.WithInt(source()), methodopt.WithInt(20)
	_, _ = o, p
	c := methodopt.New(p)
	sink(c.GetInt())
}

func flow_string() {rt.P("fixture.go:25:6 flow_string")
	o, p := methodopt.WithString(sourceString()), methodopt.WithString("c20")
	_, _ = o, p
	c := methodopt.New(o)
	sinkString(c.GetString())
}

func ctrl_string() {rt.P("fixture.go:32:6 ctrl_string")
	o, p := methodopt.WithString(sourceString()), methodopt.WithString("c20")
	_, _ = o, p
	c := methodopt.New(p)
	sinkString(c.GetString())
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
