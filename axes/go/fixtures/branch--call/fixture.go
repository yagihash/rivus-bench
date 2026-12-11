package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// branch--call: for each type a flow function and its control, which differs from it in one line.

func pickInt(c bool, a, b int) int {rt.P("fixture.go:7:6 pickInt")
	if c {
		return a
	}
	return b
}

func flow_int() {rt.P("fixture.go:14:6 flow_int")
	x := pickInt(true, source(), 20)
	sink(x)
}

func ctrl_int() {rt.P("fixture.go:19:6 ctrl_int")
	x := pickInt(false, source(), 20)
	sink(x)
}

func pickString(c bool, a, b string) string {rt.P("fixture.go:24:6 pickString")
	if c {
		return a
	}
	return b
}

func flow_string() {rt.P("fixture.go:31:6 flow_string")
	x := pickString(true, sourceString(), "c20")
	sinkString(x)
}

func ctrl_string() {rt.P("fixture.go:36:6 ctrl_string")
	x := pickString(false, sourceString(), "c20")
	sinkString(x)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
