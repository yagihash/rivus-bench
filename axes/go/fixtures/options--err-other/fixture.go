package main

import (
	"example.invalid/rbhostdep/erropt"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// options--err-other: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	v, k := source(), 20
	c, err := erropt.New(erropt.WithInt(v), erropt.WithOtherInt(k))
	if err != nil {
		return
	}
	sink(c.GetInt())
}

func ctrl_int() {rt.P("fixture.go:20:6 ctrl_int")
	v, k := source(), 20
	c, err := erropt.New(erropt.WithOtherInt(v), erropt.WithInt(k))
	if err != nil {
		return
	}
	sink(c.GetInt())
}

func flow_string() {rt.P("fixture.go:29:6 flow_string")
	v, k := sourceString(), "c20"
	c, err := erropt.New(erropt.WithString(v), erropt.WithOtherString(k))
	if err != nil {
		return
	}
	sinkString(c.GetString())
}

func ctrl_string() {rt.P("fixture.go:38:6 ctrl_string")
	v, k := sourceString(), "c20"
	c, err := erropt.New(erropt.WithOtherString(v), erropt.WithString(k))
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
