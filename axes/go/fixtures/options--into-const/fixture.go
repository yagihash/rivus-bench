package main

import (
	"example.invalid/rbhostdep/funcopt"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// options--into-const: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	v := source()
	_ = v
	var out int
	funcopt.New(funcopt.WithInt(v), funcopt.IntoInt(&out))
	sink(out)
}

func ctrl_int() {rt.P("fixture.go:19:6 ctrl_int")
	v := source()
	_ = v
	var out int
	funcopt.New(funcopt.WithInt(20), funcopt.IntoInt(&out))
	sink(out)
}

func flow_string() {rt.P("fixture.go:27:6 flow_string")
	v := sourceString()
	_ = v
	var out string
	funcopt.New(funcopt.WithString(v), funcopt.IntoString(&out))
	sinkString(out)
}

func ctrl_string() {rt.P("fixture.go:35:6 ctrl_string")
	v := sourceString()
	_ = v
	var out string
	funcopt.New(funcopt.WithString("c20"), funcopt.IntoString(&out))
	sinkString(out)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
