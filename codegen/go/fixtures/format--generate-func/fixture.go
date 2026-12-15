package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

import (
	"fmt"
	"strings"
)

//go:generate go run ../../gen -shape=format -as=func -type=CellInt,CellString

// format--generate-func: for each unit a flow function and its control, which differs from it in one line.

type CellInt struct{ v int }

func flow_int() {rt.P("fixture.go:16:6 flow_int")
	a, b := source(), 20
	_, _ = a, b
	c := CellInt{v: a}
	s := CellIntFormat(c)
	var out int
	fmt.Sscan(strings.TrimPrefix(s, "v="), &out)
	sink(out)
}

func ctrl_int() {rt.P("fixture.go:26:6 ctrl_int")
	a, b := source(), 20
	_, _ = a, b
	c := CellInt{v: b}
	s := CellIntFormat(c)
	var out int
	fmt.Sscan(strings.TrimPrefix(s, "v="), &out)
	sink(out)
}

type CellString struct{ v string }

func flow_string() {rt.P("fixture.go:38:6 flow_string")
	a, b := sourceString(), "c20"
	_, _ = a, b
	c := CellString{v: a}
	s := CellStringFormat(c)
	var out string
	fmt.Sscan(strings.TrimPrefix(s, "v="), &out)
	sinkString(out)
}

func ctrl_string() {rt.P("fixture.go:48:6 ctrl_string")
	a, b := sourceString(), "c20"
	_, _ = a, b
	c := CellString{v: b}
	s := CellStringFormat(c)
	var out string
	fmt.Sscan(strings.TrimPrefix(s, "v="), &out)
	sinkString(out)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
