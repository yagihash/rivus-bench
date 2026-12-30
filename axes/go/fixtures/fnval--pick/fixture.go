package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// fnval--pick: for each type a flow function and two controls, each of which differs from it in one line.

func runInt(x int) {rt.P("fixture.go:7:6 runInt")
	sink(x)
}

func safeInt(x int) {rt.P("fixture.go:11:6 safeInt")
	runInt(20)
}

var hookInt = runInt

func pickInt(c bool) func(int) {rt.P("fixture.go:17:6 pickInt")
	if c {
		return safeInt
	}
	return hookInt
}

func flow_int() {rt.P("fixture.go:24:6 flow_int")
	s, k := source(), 20
	_, _ = s, k
	pickInt(false)(s)
}

func ctrl_int() {rt.P("fixture.go:30:6 ctrl_int")
	s, k := source(), 20
	_, _ = s, k
	pickInt(true)(s)
}

func ctrl2_int() {rt.P("fixture.go:36:6 ctrl2_int")
	s, k := source(), 20
	_, _ = s, k
	pickInt(false)(k)
}

func runString(x string) {rt.P("fixture.go:42:6 runString")
	sinkString(x)
}

func safeString(x string) {rt.P("fixture.go:46:6 safeString")
	runString("c20")
}

var hookString = runString

func pickString(c bool) func(string) {rt.P("fixture.go:52:6 pickString")
	if c {
		return safeString
	}
	return hookString
}

func flow_string() {rt.P("fixture.go:59:6 flow_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	pickString(false)(s)
}

func ctrl_string() {rt.P("fixture.go:65:6 ctrl_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	pickString(true)(s)
}

func ctrl2_string() {rt.P("fixture.go:71:6 ctrl2_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	pickString(false)(k)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
