package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// fnval--callers: for each type a flow function and two controls, each of which differs from it in one line.

func runInt(x int) {rt.P("fixture.go:7:6 runInt")
	sink(x)
}

func safeInt(x int) {rt.P("fixture.go:11:6 safeInt")
	runInt(20)
}

var hookInt = runInt

func hInt(f func(int), v int) {rt.P("fixture.go:17:6 hInt")
	f(v)
}

func flow_int() {rt.P("fixture.go:21:6 flow_int")
	s, k := source(), 20
	_, _ = s, k
	hInt(safeInt, k)
	hInt(hookInt, s)
}

func ctrl_int() {rt.P("fixture.go:28:6 ctrl_int")
	s, k := source(), 20
	_, _ = s, k
	hInt(safeInt, k)
	hInt(safeInt, s)
}

func ctrl2_int() {rt.P("fixture.go:35:6 ctrl2_int")
	s, k := source(), 20
	_, _ = s, k
	hInt(safeInt, k)
	hInt(hookInt, k)
}

func runString(x string) {rt.P("fixture.go:42:6 runString")
	sinkString(x)
}

func safeString(x string) {rt.P("fixture.go:46:6 safeString")
	runString("c20")
}

var hookString = runString

func hString(f func(string), v string) {rt.P("fixture.go:52:6 hString")
	f(v)
}

func flow_string() {rt.P("fixture.go:56:6 flow_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	hString(safeString, k)
	hString(hookString, s)
}

func ctrl_string() {rt.P("fixture.go:63:6 ctrl_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	hString(safeString, k)
	hString(safeString, s)
}

func ctrl2_string() {rt.P("fixture.go:70:6 ctrl2_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	hString(safeString, k)
	hString(hookString, k)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
