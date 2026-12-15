package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// combo--elem-field-mapkey: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	m := map[int]int{source(): 20}
	for k, v := range m {
		_, _ = k, v
		sink(k)
	}
}

func ctrl_int() {rt.P("fixture.go:15:6 ctrl_int")
	m := map[int]int{source(): 20}
	for k, v := range m {
		_, _ = k, v
		sink(v)
	}
}

func flow_string() {rt.P("fixture.go:23:6 flow_string")
	m := map[string]string{sourceString(): "c20"}
	for k, v := range m {
		_, _ = k, v
		sinkString(k)
	}
}

func ctrl_string() {rt.P("fixture.go:31:6 ctrl_string")
	m := map[string]string{sourceString(): "c20"}
	for k, v := range m {
		_, _ = k, v
		sinkString(v)
	}
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
