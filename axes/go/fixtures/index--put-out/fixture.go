package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// index--put-out: for each type a flow function and its control, which differs from it in one line.

func putInt(m map[string]int, v int) {rt.P("fixture.go:7:6 putInt")
	m["a"] = v
}

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	m := map[string]int{}
	n := map[string]int{}
	putInt(m, source())
	putInt(n, 20)
	sink(m["a"])
}

func ctrl_int() {rt.P("fixture.go:19:6 ctrl_int")
	m := map[string]int{}
	n := map[string]int{}
	putInt(m, source())
	putInt(n, 20)
	sink(n["a"])
}

func putString(m map[string]string, v string) {rt.P("fixture.go:27:6 putString")
	m["a"] = v
}

func flow_string() {rt.P("fixture.go:31:6 flow_string")
	m := map[string]string{}
	n := map[string]string{}
	putString(m, sourceString())
	putString(n, "c20")
	sinkString(m["a"])
}

func ctrl_string() {rt.P("fixture.go:39:6 ctrl_string")
	m := map[string]string{}
	n := map[string]string{}
	putString(m, sourceString())
	putString(n, "c20")
	sinkString(n["a"])
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
