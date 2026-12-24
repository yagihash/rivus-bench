package main

import (
	"example.invalid/rbhostdep/erropt"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// options--err-const: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	v := source()
	_ = v
	c, err := erropt.New(erropt.WithInt(v))
	if err != nil {
		return
	}
	sink(c.GetInt())
}

func ctrl_int() {rt.P("fixture.go:21:6 ctrl_int")
	v := source()
	_ = v
	c, err := erropt.New(erropt.WithInt(20))
	if err != nil {
		return
	}
	sink(c.GetInt())
}

func flow_string() {rt.P("fixture.go:31:6 flow_string")
	v := sourceString()
	_ = v
	c, err := erropt.New(erropt.WithString(v))
	if err != nil {
		return
	}
	sinkString(c.GetString())
}

func ctrl_string() {rt.P("fixture.go:41:6 ctrl_string")
	v := sourceString()
	_ = v
	c, err := erropt.New(erropt.WithString("c20"))
	if err != nil {
		return
	}
	sinkString(c.GetString())
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
