package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// alias--held: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	a := 20
	b := 30
	ps := []*int{&a, &b}
	*ps[0] = source()
	sink(a)
}

func ctrl_int() {rt.P("fixture.go:15:6 ctrl_int")
	a := 20
	b := 30
	ps := []*int{&a, &b}
	*ps[0] = source()
	sink(b)
}

func flow_string() {rt.P("fixture.go:23:6 flow_string")
	a := "c20"
	b := "c30"
	ps := []*string{&a, &b}
	*ps[0] = sourceString()
	sinkString(a)
}

func ctrl_string() {rt.P("fixture.go:31:6 ctrl_string")
	a := "c20"
	b := "c30"
	ps := []*string{&a, &b}
	*ps[0] = sourceString()
	sinkString(b)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
