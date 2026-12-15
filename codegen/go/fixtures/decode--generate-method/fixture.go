package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

import "fmt"

//go:generate go run ../../gen -shape=decode -as=method -type=CellInt_alpha,CellInt_beta,CellString_alpha,CellString_beta

// decode--generate-method: for each unit a flow function and its control, which differs from it in one line.

type CellInt_alpha struct{ alpha, beta int }

func flow_int_alpha() {rt.P("fixture.go:13:6 flow_int_alpha")
	var c CellInt_alpha
	m := map[string]string{"alpha": fmt.Sprint(source()), "beta": fmt.Sprint(20)}
	c.Decode(m)
	sink(c.alpha)
}

func ctrl_int_alpha() {rt.P("fixture.go:20:6 ctrl_int_alpha")
	var c CellInt_alpha
	m := map[string]string{"alpha": fmt.Sprint(source()), "beta": fmt.Sprint(20)}
	c.Decode(m)
	sink(c.beta)
}

type CellInt_beta struct{ alpha, beta int }

func flow_int_beta() {rt.P("fixture.go:29:6 flow_int_beta")
	var c CellInt_beta
	m := map[string]string{"beta": fmt.Sprint(source()), "alpha": fmt.Sprint(20)}
	c.Decode(m)
	sink(c.beta)
}

func ctrl_int_beta() {rt.P("fixture.go:36:6 ctrl_int_beta")
	var c CellInt_beta
	m := map[string]string{"beta": fmt.Sprint(source()), "alpha": fmt.Sprint(20)}
	c.Decode(m)
	sink(c.alpha)
}

type CellString_alpha struct{ alpha, beta string }

func flow_string_alpha() {rt.P("fixture.go:45:6 flow_string_alpha")
	var c CellString_alpha
	m := map[string]string{"alpha": fmt.Sprint(sourceString()), "beta": fmt.Sprint("c20")}
	c.Decode(m)
	sinkString(c.alpha)
}

func ctrl_string_alpha() {rt.P("fixture.go:52:6 ctrl_string_alpha")
	var c CellString_alpha
	m := map[string]string{"alpha": fmt.Sprint(sourceString()), "beta": fmt.Sprint("c20")}
	c.Decode(m)
	sinkString(c.beta)
}

type CellString_beta struct{ alpha, beta string }

func flow_string_beta() {rt.P("fixture.go:61:6 flow_string_beta")
	var c CellString_beta
	m := map[string]string{"beta": fmt.Sprint(sourceString()), "alpha": fmt.Sprint("c20")}
	c.Decode(m)
	sinkString(c.beta)
}

func ctrl_string_beta() {rt.P("fixture.go:68:6 ctrl_string_beta")
	var c CellString_beta
	m := map[string]string{"beta": fmt.Sprint(sourceString()), "alpha": fmt.Sprint("c20")}
	c.Decode(m)
	sinkString(c.alpha)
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
