package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

import "fmt"

//go:generate go run ../../gen -shape=encode -as=func -type=CellInt_alpha,CellInt_beta,CellString_alpha,CellString_beta

// encode--generate-func: for each unit a flow function and its control, which differs from it in one line.

type CellInt_alpha struct{ alpha, beta int }

func flow_int_alpha() {rt.P("fixture.go:13:6 flow_int_alpha")
	c := CellInt_alpha{alpha: source(), beta: 20}
	m := CellInt_alphaEncode(c)
	var out int
	fmt.Sscan(m["alpha"], &out)
	sink(out)
}

func ctrl_int_alpha() {rt.P("fixture.go:21:6 ctrl_int_alpha")
	c := CellInt_alpha{alpha: source(), beta: 20}
	m := CellInt_alphaEncode(c)
	var out int
	fmt.Sscan(m["beta"], &out)
	sink(out)
}

type CellInt_beta struct{ alpha, beta int }

func flow_int_beta() {rt.P("fixture.go:31:6 flow_int_beta")
	c := CellInt_beta{beta: source(), alpha: 20}
	m := CellInt_betaEncode(c)
	var out int
	fmt.Sscan(m["beta"], &out)
	sink(out)
}

func ctrl_int_beta() {rt.P("fixture.go:39:6 ctrl_int_beta")
	c := CellInt_beta{beta: source(), alpha: 20}
	m := CellInt_betaEncode(c)
	var out int
	fmt.Sscan(m["alpha"], &out)
	sink(out)
}

type CellString_alpha struct{ alpha, beta string }

func flow_string_alpha() {rt.P("fixture.go:49:6 flow_string_alpha")
	c := CellString_alpha{alpha: sourceString(), beta: "c20"}
	m := CellString_alphaEncode(c)
	var out string
	fmt.Sscan(m["alpha"], &out)
	sinkString(out)
}

func ctrl_string_alpha() {rt.P("fixture.go:57:6 ctrl_string_alpha")
	c := CellString_alpha{alpha: sourceString(), beta: "c20"}
	m := CellString_alphaEncode(c)
	var out string
	fmt.Sscan(m["beta"], &out)
	sinkString(out)
}

type CellString_beta struct{ alpha, beta string }

func flow_string_beta() {rt.P("fixture.go:67:6 flow_string_beta")
	c := CellString_beta{beta: sourceString(), alpha: "c20"}
	m := CellString_betaEncode(c)
	var out string
	fmt.Sscan(m["beta"], &out)
	sinkString(out)
}

func ctrl_string_beta() {rt.P("fixture.go:75:6 ctrl_string_beta")
	c := CellString_beta{beta: sourceString(), alpha: "c20"}
	m := CellString_betaEncode(c)
	var out string
	fmt.Sscan(m["alpha"], &out)
	sinkString(out)
}

var flowVariants = map[string]func(){
	"flow_int_alpha": flow_int_alpha,
	"ctrl_int_alpha": ctrl_int_alpha,
	"flow_int_beta": flow_int_beta,
	"ctrl_int_beta": ctrl_int_beta,
	"flow_string_alpha": flow_string_alpha,
	"ctrl_string_alpha": ctrl_string_alpha,
	"flow_string_beta": flow_string_beta,
	"ctrl_string_beta": ctrl_string_beta,
}
