package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// alias--local: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	a := 20
	b := 30
	p := &a
	*p = source()
	_ = b
	sink(a)
}

func ctrl_int() {rt.P("fixture.go:16:6 ctrl_int")
	a := 20
	b := 30
	p := &a
	*p = source()
	_ = b
	sink(b)
}

func flow_string() {rt.P("fixture.go:25:6 flow_string")
	a := "c20"
	b := "c30"
	p := &a
	*p = sourceString()
	_ = b
	sinkString(a)
}

func ctrl_string() {rt.P("fixture.go:34:6 ctrl_string")
	a := "c20"
	b := "c30"
	p := &a
	*p = sourceString()
	_ = b
	sinkString(b)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
