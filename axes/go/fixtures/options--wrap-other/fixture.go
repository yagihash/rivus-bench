package main

import (
	"example.invalid/rbhostdep/wrapopt"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// options--wrap-other: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	v, k := source(), 20
	c := wrapopt.New(wrapopt.WithInt(v), wrapopt.WithOtherInt(k))
	sink(c.GetInt())
}

func ctrl_int() {rt.P("fixture.go:17:6 ctrl_int")
	v, k := source(), 20
	c := wrapopt.New(wrapopt.WithOtherInt(v), wrapopt.WithInt(k))
	sink(c.GetInt())
}

func flow_string() {rt.P("fixture.go:23:6 flow_string")
	v, k := sourceString(), "c20"
	c := wrapopt.New(wrapopt.WithString(v), wrapopt.WithOtherString(k))
	sinkString(c.GetString())
}

func ctrl_string() {rt.P("fixture.go:29:6 ctrl_string")
	v, k := sourceString(), "c20"
	c := wrapopt.New(wrapopt.WithOtherString(v), wrapopt.WithString(k))
	sinkString(c.GetString())
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
