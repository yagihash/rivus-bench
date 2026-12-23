package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// shared--field: for each type a flow function and its control, which differs from it in one line.

type regInt struct{ v int }

var oneIntReg, twoIntReg = &regInt{v: 20}, &regInt{v: 30}

func getInt() *regInt {rt.P("fixture.go:11:6 getInt")
	return oneIntReg
}

func otherInt() *regInt {rt.P("fixture.go:15:6 otherInt")
	return twoIntReg
}

func flow_int() {rt.P("fixture.go:19:6 flow_int")
	getInt().v = source()
	sink(getInt().v)
}

func ctrl_int() {rt.P("fixture.go:24:6 ctrl_int")
	getInt().v = source()
	sink(otherInt().v)
}

type regString struct{ v string }

var oneStringReg, twoStringReg = &regString{v: "c20"}, &regString{v: "c30"}

func getString() *regString {rt.P("fixture.go:33:6 getString")
	return oneStringReg
}

func otherString() *regString {rt.P("fixture.go:37:6 otherString")
	return twoStringReg
}

func flow_string() {rt.P("fixture.go:41:6 flow_string")
	getString().v = sourceString()
	sinkString(getString().v)
}

func ctrl_string() {rt.P("fixture.go:46:6 ctrl_string")
	getString().v = sourceString()
	sinkString(otherString().v)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
