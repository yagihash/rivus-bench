package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// field--copy-loop: for each type a flow function and its control, which differs from it in one line.

type itmInt struct{ a, b int }

func dupInt(es []itmInt) []itmInt {rt.P("fixture.go:9:6 dupInt")
	var out []itmInt
	for _, e := range es {
		out = append(out, e)
	}
	return out
}

func flow_int() {rt.P("fixture.go:17:6 flow_int")
	es := dupInt([]itmInt{{a: source(), b: 20}})
	sink(es[0].a)
}

func ctrl_int() {rt.P("fixture.go:22:6 ctrl_int")
	es := dupInt([]itmInt{{a: source(), b: 20}})
	sink(es[0].b)
}

type itmString struct{ a, b string }

func dupString(es []itmString) []itmString {rt.P("fixture.go:29:6 dupString")
	var out []itmString
	for _, e := range es {
		out = append(out, e)
	}
	return out
}

func flow_string() {rt.P("fixture.go:37:6 flow_string")
	es := dupString([]itmString{{a: sourceString(), b: "c20"}})
	sinkString(es[0].a)
}

func ctrl_string() {rt.P("fixture.go:42:6 ctrl_string")
	es := dupString([]itmString{{a: sourceString(), b: "c20"}})
	sinkString(es[0].b)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
