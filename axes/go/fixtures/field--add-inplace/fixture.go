package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// field--add-inplace: for each type a flow function and its control, which differs from it in one line.

type itmInt struct{ a, b int }

func pushInt(es *[]itmInt, e itmInt) {rt.P("fixture.go:9:6 pushInt")
	*es = append(*es, e)
}

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	var es []itmInt
	pushInt(&es, itmInt{a: source(), b: 20})
	sink(es[0].a)
}

func ctrl_int() {rt.P("fixture.go:19:6 ctrl_int")
	var es []itmInt
	pushInt(&es, itmInt{a: source(), b: 20})
	sink(es[0].b)
}

type itmString struct{ a, b string }

func pushString(es *[]itmString, e itmString) {rt.P("fixture.go:27:6 pushString")
	*es = append(*es, e)
}

func flow_string() {rt.P("fixture.go:31:6 flow_string")
	var es []itmString
	pushString(&es, itmString{a: sourceString(), b: "c20"})
	sinkString(es[0].a)
}

func ctrl_string() {rt.P("fixture.go:37:6 ctrl_string")
	var es []itmString
	pushString(&es, itmString{a: sourceString(), b: "c20"})
	sinkString(es[0].b)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
