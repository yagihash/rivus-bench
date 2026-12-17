package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// field--wrap-result: for each type a flow function and its control, which differs from it in one line.

type itmInt struct{ a, b int }

func tryInt(e itmInt) (itmInt, error) {rt.P("fixture.go:9:6 tryInt")
	return e, nil
}

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	xs := []itmInt{{a: source(), b: 20}}
	e, err := tryInt(xs[0])
	if err == nil {
		sink(e.a)
	}
}

func ctrl_int() {rt.P("fixture.go:21:6 ctrl_int")
	xs := []itmInt{{a: source(), b: 20}}
	e, err := tryInt(xs[0])
	if err == nil {
		sink(e.b)
	}
}

type itmString struct{ a, b string }

func tryString(e itmString) (itmString, error) {rt.P("fixture.go:31:6 tryString")
	return e, nil
}

func flow_string() {rt.P("fixture.go:35:6 flow_string")
	xs := []itmString{{a: sourceString(), b: "c20"}}
	e, err := tryString(xs[0])
	if err == nil {
		sinkString(e.a)
	}
}

func ctrl_string() {rt.P("fixture.go:43:6 ctrl_string")
	xs := []itmString{{a: sourceString(), b: "c20"}}
	e, err := tryString(xs[0])
	if err == nil {
		sinkString(e.b)
	}
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
