package main

import (
	"example.invalid/rbhostdep/methodopt"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// options--method-const: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	v := source()
	_ = v
	c := methodopt.New(methodopt.WithInt(v))
	sink(c.GetInt())
}

func ctrl_int() {rt.P("fixture.go:18:6 ctrl_int")
	v := source()
	_ = v
	c := methodopt.New(methodopt.WithInt(20))
	sink(c.GetInt())
}

func flow_string() {rt.P("fixture.go:25:6 flow_string")
	v := sourceString()
	_ = v
	c := methodopt.New(methodopt.WithString(v))
	sinkString(c.GetString())
}

func ctrl_string() {rt.P("fixture.go:32:6 ctrl_string")
	v := sourceString()
	_ = v
	c := methodopt.New(methodopt.WithString("c20"))
	sinkString(c.GetString())
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
