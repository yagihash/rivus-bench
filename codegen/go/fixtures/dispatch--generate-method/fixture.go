package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

//go:generate go run ../../gen -shape=dispatch -as=method -type=GetterInt,GetterString

// dispatch--generate-method: for each unit a flow function and its control, which differs from it in one line.

type GetterInt interface {
	Alpha() int
	Beta() int
}

func flow_int() {rt.P("fixture.go:14:6 flow_int")
	m := &MockGetterInt{AlphaRet: source(), BetaRet: 20}
	var g GetterInt = m
	sink(g.Alpha())
}

func ctrl_int() {rt.P("fixture.go:20:6 ctrl_int")
	m := &MockGetterInt{AlphaRet: source(), BetaRet: 20}
	var g GetterInt = m
	sink(g.Beta())
}

type GetterString interface {
	Alpha() string
	Beta() string
}

func flow_string() {rt.P("fixture.go:31:6 flow_string")
	m := &MockGetterString{AlphaRet: sourceString(), BetaRet: "c20"}
	var g GetterString = m
	sinkString(g.Alpha())
}

func ctrl_string() {rt.P("fixture.go:37:6 ctrl_string")
	m := &MockGetterString{AlphaRet: sourceString(), BetaRet: "c20"}
	var g GetterString = m
	sinkString(g.Beta())
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
