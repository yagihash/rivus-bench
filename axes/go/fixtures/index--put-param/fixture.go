package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// index--put-param: for each type a flow function and its control, which differs from it in one line.

func viaInt(v, w int) int {rt.P("fixture.go:7:6 viaInt")
	m := map[string]int{}
	m["a"] = v
	m["b"] = w
	return m["a"]
}

func flow_int() {rt.P("fixture.go:14:6 flow_int")
	sink(viaInt(source(), 20))
}

func ctrl_int() {rt.P("fixture.go:18:6 ctrl_int")
	sink(viaInt(20, source()))
}

func viaString(v, w string) string {rt.P("fixture.go:22:6 viaString")
	m := map[string]string{}
	m["a"] = v
	m["b"] = w
	return m["a"]
}

func flow_string() {rt.P("fixture.go:29:6 flow_string")
	sinkString(viaString(sourceString(), "c20"))
}

func ctrl_string() {rt.P("fixture.go:33:6 ctrl_string")
	sinkString(viaString("c20", sourceString()))
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
