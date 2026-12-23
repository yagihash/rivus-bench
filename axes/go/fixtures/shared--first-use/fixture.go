package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// shared--first-use: for each type a flow function and its control, which differs from it in one line.

type regInt struct{ v, w int }

var cacheInt *regInt

func oneInt() *regInt {rt.P("fixture.go:11:6 oneInt")
	if cacheInt == nil {
		cacheInt = &regInt{v: 20, w: 30}
	}
	return cacheInt
}

func flow_int() {rt.P("fixture.go:18:6 flow_int")
	cacheInt = nil
	oneInt().v = source()
	sink(oneInt().v)
}

func ctrl_int() {rt.P("fixture.go:24:6 ctrl_int")
	cacheInt = nil
	oneInt().v = source()
	sink(oneInt().w)
}

type regString struct{ v, w string }

var cacheString *regString

func oneString() *regString {rt.P("fixture.go:34:6 oneString")
	if cacheString == nil {
		cacheString = &regString{v: "c20", w: "c30"}
	}
	return cacheString
}

func flow_string() {rt.P("fixture.go:41:6 flow_string")
	cacheString = nil
	oneString().v = sourceString()
	sinkString(oneString().v)
}

func ctrl_string() {rt.P("fixture.go:47:6 ctrl_string")
	cacheString = nil
	oneString().v = sourceString()
	sinkString(oneString().w)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
