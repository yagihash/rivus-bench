package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// overwrite--call: for each type a flow function and its control, which differs from it in one line.

func replaceInt(old, v int) int {rt.P("fixture.go:7:6 replaceInt")
	return v
}

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	x, y := source(), 20
	y = replaceInt(y, 30)
	sink(x)
	_ = y
}

func ctrl_int() {rt.P("fixture.go:18:6 ctrl_int")
	x, y := source(), 20
	x = replaceInt(x, 30)
	sink(x)
	_ = y
}

func replaceString(old, v string) string {rt.P("fixture.go:25:6 replaceString")
	return v
}

func flow_string() {rt.P("fixture.go:29:6 flow_string")
	x, y := sourceString(), "c20"
	y = replaceString(y, "c30")
	sinkString(x)
	_ = y
}

func ctrl_string() {rt.P("fixture.go:36:6 ctrl_string")
	x, y := sourceString(), "c20"
	x = replaceString(x, "c30")
	sinkString(x)
	_ = y
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
