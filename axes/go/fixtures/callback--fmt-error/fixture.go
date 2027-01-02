package main

import (
	"fmt"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// callback--fmt-error: for each type a flow function and two controls, each of which differs from it in one line.

type EInt struct{ a, b int }

func (e *EInt) Error() string {rt.P("fixture.go:13:16 EInt.Error")
	sink(e.a)
	return ""
}

func flow_int() {rt.P("fixture.go:18:6 flow_int")
	s, k := source(), 20
	_, _ = s, k
	var err error = &EInt{s, k}
	_ = fmt.Sprintln(err)
}

func ctrl_int() {rt.P("fixture.go:25:6 ctrl_int")
	s, k := source(), 20
	_, _ = s, k
	var err error = &EInt{k, s}
	_ = fmt.Sprintln(err)
}

func ctrl2_int() {rt.P("fixture.go:32:6 ctrl2_int")
	s, k := source(), 20
	_, _ = s, k
	var err error = &EInt{k, k}
	_ = fmt.Sprintln(err)
}

type EString struct{ a, b string }

func (e *EString) Error() string {rt.P("fixture.go:41:19 EString.Error")
	sinkString(e.a)
	return ""
}

func flow_string() {rt.P("fixture.go:46:6 flow_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	var err error = &EString{s, k}
	_ = fmt.Sprintln(err)
}

func ctrl_string() {rt.P("fixture.go:53:6 ctrl_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	var err error = &EString{k, s}
	_ = fmt.Sprintln(err)
}

func ctrl2_string() {rt.P("fixture.go:60:6 ctrl2_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	var err error = &EString{k, k}
	_ = fmt.Sprintln(err)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
