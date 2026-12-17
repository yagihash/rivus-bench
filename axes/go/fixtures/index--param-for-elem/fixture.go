package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// index--param-for-elem: for each type a flow function and its control, which differs from it in one line.

func readForInt(es []int) int {rt.P("fixture.go:7:6 readForInt")
	for _, e := range es {
		return e
	}
	return 30
}

func flow_int() {rt.P("fixture.go:14:6 flow_int")
	sink(readForInt([]int{source(), 20}))
}

func ctrl_int() {rt.P("fixture.go:18:6 ctrl_int")
	sink(readForInt([]int{20, source()}))
}

func readForString(es []string) string {rt.P("fixture.go:22:6 readForString")
	for _, e := range es {
		return e
	}
	return "c30"
}

func flow_string() {rt.P("fixture.go:29:6 flow_string")
	sinkString(readForString([]string{sourceString(), "c20"}))
}

func ctrl_string() {rt.P("fixture.go:33:6 ctrl_string")
	sinkString(readForString([]string{"c20", sourceString()}))
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
