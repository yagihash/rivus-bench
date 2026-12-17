package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// index--param-next-fld: for each type a flow function and its control, which differs from it in one line.

type itmInt struct {
	a int
	b int
}

func pullInt(es []itmInt) func() (itmInt, bool) {rt.P("fixture.go:12:6 pullInt")
	i := 0
	return func() (itmInt, bool) {rt.P("fixture.go:14:9 func-lit")
		if i >= len(es) {
			var z itmInt
			return z, false
		}
		v := es[i]
		i++
		return v, true
	}
}

func readNextInt(es []itmInt) int {rt.P("fixture.go:25:6 readNextInt")
	next := pullInt(es)
	if e, ok := next(); ok {
		return e.a
	}
	return 30
}

func flow_int() {rt.P("fixture.go:33:6 flow_int")
	sink(readNextInt([]itmInt{{a: source(), b: 20}}))
}

func ctrl_int() {rt.P("fixture.go:37:6 ctrl_int")
	sink(readNextInt([]itmInt{{a: 20, b: source()}}))
}

type itmString struct {
	a string
	b string
}

func pullString(es []itmString) func() (itmString, bool) {rt.P("fixture.go:46:6 pullString")
	i := 0
	return func() (itmString, bool) {rt.P("fixture.go:48:9 func-lit")
		if i >= len(es) {
			var z itmString
			return z, false
		}
		v := es[i]
		i++
		return v, true
	}
}

func readNextString(es []itmString) string {rt.P("fixture.go:59:6 readNextString")
	next := pullString(es)
	if e, ok := next(); ok {
		return e.a
	}
	return "c30"
}

func flow_string() {rt.P("fixture.go:67:6 flow_string")
	sinkString(readNextString([]itmString{{a: sourceString(), b: "c20"}}))
}

func ctrl_string() {rt.P("fixture.go:71:6 ctrl_string")
	sinkString(readNextString([]itmString{{a: "c20", b: sourceString()}}))
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
