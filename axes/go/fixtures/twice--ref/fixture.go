package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// twice--ref: for each type a flow function and two controls, each of which differs from it in one line.

func fString(q *string, x string) {rt.P("fixture.go:7:6 fString")
	*q = "p" + x
	*q = x
}

func gString(q *string, x string) {rt.P("fixture.go:12:6 gString")
	*q = "p" + x
	*q = "c30"
}

func flow_string() {rt.P("fixture.go:17:6 flow_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	var v string
	fString(&v, s)
	sinkString(v)
}

func ctrl_string() {rt.P("fixture.go:25:6 ctrl_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	var v string
	gString(&v, s)
	sinkString(v)
}

func ctrl2_string() {rt.P("fixture.go:33:6 ctrl2_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	var v string
	fString(&v, k)
	sinkString(v)
}

var flowVariants = map[string]func(){
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
