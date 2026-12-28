package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// defer--direct: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	a := source()
	x, y := a, 20
	s := x
	defer sink(s)
	s = y
}

func ctrl_int() {rt.P("fixture.go:15:6 ctrl_int")
	a := source()
	x, y := 20, a
	s := x
	defer sink(s)
	s = y
}

func flow_string() {rt.P("fixture.go:23:6 flow_string")
	a := sourceString()
	x, y := a, "c20"
	s := x
	defer sinkString(s)
	s = y
}

func ctrl_string() {rt.P("fixture.go:31:6 ctrl_string")
	a := sourceString()
	x, y := "c20", a
	s := x
	defer sinkString(s)
	s = y
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
