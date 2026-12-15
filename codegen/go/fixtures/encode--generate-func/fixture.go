package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

import "fmt"

//go:generate go run ../../gen -shape=encode -as=func -type=CellInt,CellString

// encode--generate-func: for each unit a flow function and its control, which differs from it in one line.

type CellInt struct{ alpha, beta int }

func flow_int_alpha() {rt.P("fixture.go:13:6 flow_int_alpha")
	c := CellInt{alpha: source(), beta: 20}
	m := CellIntEncode(c)
	var out int
	fmt.Sscan(m["alpha"], &out)
	sink(out)
}

func ctrl_int_alpha() {rt.P("fixture.go:21:6 ctrl_int_alpha")
	c := CellInt{alpha: source(), beta: 20}
	m := CellIntEncode(c)
	var out int
	fmt.Sscan(m["beta"], &out)
	sink(out)
}

func flow_int_beta() {rt.P("fixture.go:29:6 flow_int_beta")
	c := CellInt{beta: source(), alpha: 20}
	m := CellIntEncode(c)
	var out int
	fmt.Sscan(m["beta"], &out)
	sink(out)
}

func ctrl_int_beta() {rt.P("fixture.go:37:6 ctrl_int_beta")
	c := CellInt{beta: source(), alpha: 20}
	m := CellIntEncode(c)
	var out int
	fmt.Sscan(m["alpha"], &out)
	sink(out)
}

type CellString struct{ alpha, beta string }

func flow_string_alpha() {rt.P("fixture.go:47:6 flow_string_alpha")
	c := CellString{alpha: sourceString(), beta: "c20"}
	m := CellStringEncode(c)
	var out string
	fmt.Sscan(m["alpha"], &out)
	sinkString(out)
}

func ctrl_string_alpha() {rt.P("fixture.go:55:6 ctrl_string_alpha")
	c := CellString{alpha: sourceString(), beta: "c20"}
	m := CellStringEncode(c)
	var out string
	fmt.Sscan(m["beta"], &out)
	sinkString(out)
}

func flow_string_beta() {rt.P("fixture.go:63:6 flow_string_beta")
	c := CellString{beta: sourceString(), alpha: "c20"}
	m := CellStringEncode(c)
	var out string
	fmt.Sscan(m["beta"], &out)
	sinkString(out)
}

func ctrl_string_beta() {rt.P("fixture.go:71:6 ctrl_string_beta")
	c := CellString{beta: sourceString(), alpha: "c20"}
	m := CellStringEncode(c)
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
