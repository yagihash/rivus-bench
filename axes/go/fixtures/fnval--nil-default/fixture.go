package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// fnval--nil-default: for each type a flow function and two controls, each of which differs from it in one line.

func runInt(x int) {rt.P("fixture.go:7:6 runInt")
	sink(x)
}

func safeInt(x int) {rt.P("fixture.go:11:6 safeInt")
	runInt(20)
}

func hInt(f func(int), v int) {rt.P("fixture.go:15:6 hInt")
	if f == nil {
		f = func(int) {rt.P("fixture.go:17:7 func-lit")
		}
	}
	f(v)
}

func flow_int() {rt.P("fixture.go:23:6 flow_int")
	s, k := source(), 20
	_, _ = s, k
	hInt(runInt, s)
}

func ctrl_int() {rt.P("fixture.go:29:6 ctrl_int")
	s, k := source(), 20
	_, _ = s, k
	hInt(safeInt, s)
}

func ctrl2_int() {rt.P("fixture.go:35:6 ctrl2_int")
	s, k := source(), 20
	_, _ = s, k
	hInt(runInt, k)
}

func runString(x string) {rt.P("fixture.go:41:6 runString")
	sinkString(x)
}

func safeString(x string) {rt.P("fixture.go:45:6 safeString")
	runString("c20")
}

func hString(f func(string), v string) {rt.P("fixture.go:49:6 hString")
	if f == nil {
		f = func(string) {rt.P("fixture.go:51:7 func-lit")
		}
	}
	f(v)
}

func flow_string() {rt.P("fixture.go:57:6 flow_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	hString(runString, s)
}

func ctrl_string() {rt.P("fixture.go:63:6 ctrl_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	hString(safeString, s)
}

func ctrl2_string() {rt.P("fixture.go:69:6 ctrl2_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	hString(runString, k)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
