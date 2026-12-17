package main

import (
	"iter"
	"slices"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// index--param-next-elem: for each type a flow function and its control, which differs from it in one line.

func readNextInt(es []int) int {rt.P("fixture.go:12:6 readNextInt")
	next, stop := iter.Pull(slices.Values(es))
	defer stop()
	e, ok := next()
	if ok {
		return e
	}
	return 30
}

func flow_int() {rt.P("fixture.go:22:6 flow_int")
	sink(readNextInt([]int{source(), 20}))
}

func ctrl_int() {rt.P("fixture.go:26:6 ctrl_int")
	sink(readNextInt([]int{20, source()}))
}

func readNextString(es []string) string {rt.P("fixture.go:30:6 readNextString")
	next, stop := iter.Pull(slices.Values(es))
	defer stop()
	e, ok := next()
	if ok {
		return e
	}
	return "c30"
}

func flow_string() {rt.P("fixture.go:40:6 flow_string")
	sinkString(readNextString([]string{sourceString(), "c20"}))
}

func ctrl_string() {rt.P("fixture.go:44:6 ctrl_string")
	sinkString(readNextString([]string{"c20", sourceString()}))
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
