package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// combo--alias-elem-into-iter: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	a := 20
	b := 30
	_ = b
	xs := []*int{&a}
	for _, p := range xs {
		*p = source()
	}
	sink(a)
}

func ctrl_int() {rt.P("fixture.go:18:6 ctrl_int")
	a := 20
	b := 30
	_ = b
	xs := []*int{&b}
	for _, p := range xs {
		*p = source()
	}
	sink(a)
}

func flow_string() {rt.P("fixture.go:29:6 flow_string")
	a := "c20"
	b := "c30"
	_ = b
	xs := []*string{&a}
	for _, p := range xs {
		*p = sourceString()
	}
	sinkString(a)
}

func ctrl_string() {rt.P("fixture.go:40:6 ctrl_string")
	a := "c20"
	b := "c30"
	_ = b
	xs := []*string{&b}
	for _, p := range xs {
		*p = sourceString()
	}
	sinkString(a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
