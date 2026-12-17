package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// index--param-next-elem: for each type a flow function and its control, which differs from it in one line.

func pullInt(es []int) func() (int, bool) {rt.P("fixture.go:7:6 pullInt")
	i := 0
	return func() (int, bool) {rt.P("fixture.go:9:9 func-lit")
		if i >= len(es) {
			var z int
			return z, false
		}
		v := es[i]
		i++
		return v, true
	}
}

func readNextInt(es []int) int {rt.P("fixture.go:20:6 readNextInt")
	next := pullInt(es)
	if e, ok := next(); ok {
		return e
	}
	return 30
}

func flow_int() {rt.P("fixture.go:28:6 flow_int")
	sink(readNextInt([]int{source(), 20}))
}

func ctrl_int() {rt.P("fixture.go:32:6 ctrl_int")
	sink(readNextInt([]int{20, source()}))
}

func pullString(es []string) func() (string, bool) {rt.P("fixture.go:36:6 pullString")
	i := 0
	return func() (string, bool) {rt.P("fixture.go:38:9 func-lit")
		if i >= len(es) {
			var z string
			return z, false
		}
		v := es[i]
		i++
		return v, true
	}
}

func readNextString(es []string) string {rt.P("fixture.go:49:6 readNextString")
	next := pullString(es)
	if e, ok := next(); ok {
		return e
	}
	return "c30"
}

func flow_string() {rt.P("fixture.go:57:6 flow_string")
	sinkString(readNextString([]string{sourceString(), "c20"}))
}

func ctrl_string() {rt.P("fixture.go:61:6 ctrl_string")
	sinkString(readNextString([]string{"c20", sourceString()}))
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
