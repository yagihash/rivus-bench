package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// index--param-generic-fld: for each type a flow function and its control, which differs from it in one line.

type itmInt struct{ a int }

func firstGenInt[E any](es []E) E {rt.P("fixture.go:9:6 firstGenInt")
	return es[0]
}

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	sink(firstGenInt([]itmInt{{a: source()}, {a: 20}}).a)
}

func ctrl_int() {rt.P("fixture.go:17:6 ctrl_int")
	sink(firstGenInt([]itmInt{{a: 20}, {a: source()}}).a)
}

type itmString struct{ a string }

func firstGenString[E any](es []E) E {rt.P("fixture.go:23:6 firstGenString")
	return es[0]
}

func flow_string() {rt.P("fixture.go:27:6 flow_string")
	sinkString(firstGenString([]itmString{{a: sourceString()}, {a: "c20"}}).a)
}

func ctrl_string() {rt.P("fixture.go:31:6 ctrl_string")
	sinkString(firstGenString([]itmString{{a: "c20"}, {a: sourceString()}}).a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
