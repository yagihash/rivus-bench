package main

import (
	"example.invalid/rbhostdep/funcopt"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// options--into-other: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	v := source()
	var out, other int
	_ = other
	funcopt.New(funcopt.WithInt(v), funcopt.IntoInt(&out))
	sink(out)
}

func ctrl_int() {rt.P("fixture.go:19:6 ctrl_int")
	v := source()
	var out, other int
	_ = other
	funcopt.New(funcopt.WithInt(v), funcopt.IntoInt(&other))
	sink(out)
}

func flow_string() {rt.P("fixture.go:27:6 flow_string")
	v := sourceString()
	var out, other string
	_ = other
	funcopt.New(funcopt.WithString(v), funcopt.IntoString(&out))
	sinkString(out)
}

func ctrl_string() {rt.P("fixture.go:35:6 ctrl_string")
	v := sourceString()
	var out, other string
	_ = other
	funcopt.New(funcopt.WithString(v), funcopt.IntoString(&other))
	sinkString(out)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
