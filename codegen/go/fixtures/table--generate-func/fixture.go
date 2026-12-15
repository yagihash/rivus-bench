package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

//go:generate go run ../../gen -shape=table -as=func -type=FieldInt,FieldString

// table--generate-func: for each unit a flow function and its control, which differs from it in one line.

type FieldInt int

const (
	Vi FieldInt = iota
	Wi
)

func flow_int() {rt.P("fixture.go:16:6 flow_int")
	a, b := source(), 20
	m := map[string]int{}
	m[FieldIntName(Vi)] = a
	m[FieldIntName(Wi)] = b
	sink(m["Vi"])
}

func ctrl_int() {rt.P("fixture.go:24:6 ctrl_int")
	a, b := source(), 20
	m := map[string]int{}
	m[FieldIntName(Vi)] = a
	m[FieldIntName(Wi)] = b
	sink(m["Wi"])
}

type FieldString int

const (
	Vs FieldString = iota
	Ws
)

func flow_string() {rt.P("fixture.go:39:6 flow_string")
	a, b := sourceString(), "c20"
	m := map[string]string{}
	m[FieldStringName(Vs)] = a
	m[FieldStringName(Ws)] = b
	sinkString(m["Vs"])
}

func ctrl_string() {rt.P("fixture.go:47:6 ctrl_string")
	a, b := sourceString(), "c20"
	m := map[string]string{}
	m[FieldStringName(Vs)] = a
	m[FieldStringName(Ws)] = b
	sinkString(m["Ws"])
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
