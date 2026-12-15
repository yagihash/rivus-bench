package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

import "fmt"

//go:generate go run ../../gen -shape=decode -as=func -type=CellInt,CellString

// decode--generate-func: for each unit a flow function and its control, which differs from it in one line.

type CellInt struct{ alpha, beta int }

func flow_int_alpha() {rt.P("fixture.go:13:6 flow_int_alpha")
	m := map[string]string{"alpha": fmt.Sprint(source()), "beta": fmt.Sprint(20)}
	c := DecodeCellInt(m)
	sink(c.alpha)
}

func ctrl_int_alpha() {rt.P("fixture.go:19:6 ctrl_int_alpha")
	m := map[string]string{"alpha": fmt.Sprint(source()), "beta": fmt.Sprint(20)}
	c := DecodeCellInt(m)
	sink(c.beta)
}

func flow_int_beta() {rt.P("fixture.go:25:6 flow_int_beta")
	m := map[string]string{"beta": fmt.Sprint(source()), "alpha": fmt.Sprint(20)}
	c := DecodeCellInt(m)
	sink(c.beta)
}

func ctrl_int_beta() {rt.P("fixture.go:31:6 ctrl_int_beta")
	m := map[string]string{"beta": fmt.Sprint(source()), "alpha": fmt.Sprint(20)}
	c := DecodeCellInt(m)
	sink(c.alpha)
}

type CellString struct{ alpha, beta string }

func flow_string_alpha() {rt.P("fixture.go:39:6 flow_string_alpha")
	m := map[string]string{"alpha": fmt.Sprint(sourceString()), "beta": fmt.Sprint("c20")}
	c := DecodeCellString(m)
	sinkString(c.alpha)
}

func ctrl_string_alpha() {rt.P("fixture.go:45:6 ctrl_string_alpha")
	m := map[string]string{"alpha": fmt.Sprint(sourceString()), "beta": fmt.Sprint("c20")}
	c := DecodeCellString(m)
	sinkString(c.beta)
}

func flow_string_beta() {rt.P("fixture.go:51:6 flow_string_beta")
	m := map[string]string{"beta": fmt.Sprint(sourceString()), "alpha": fmt.Sprint("c20")}
	c := DecodeCellString(m)
	sinkString(c.beta)
}

func ctrl_string_beta() {rt.P("fixture.go:57:6 ctrl_string_beta")
	m := map[string]string{"beta": fmt.Sprint(sourceString()), "alpha": fmt.Sprint("c20")}
	c := DecodeCellString(m)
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
