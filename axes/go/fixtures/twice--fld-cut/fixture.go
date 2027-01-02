package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// twice--fld-cut: for each type a flow function and two controls, each of which differs from it in one line.

type OString struct {
	a string
}

func fString(x string) OString {rt.P("fixture.go:11:6 fString")
	var b OString
	b.a = "p" + x
	b.a = x[1:]
	return b
}

func gString(x string) OString {rt.P("fixture.go:18:6 gString")
	var b OString
	b.a = "p" + x
	b.a = "c30"
	return b
}

func flow_string() {rt.P("fixture.go:25:6 flow_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	b := fString(s)
	sinkString(b.a)
}

func ctrl_string() {rt.P("fixture.go:32:6 ctrl_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	b := gString(s)
	sinkString(b.a)
}

func ctrl2_string() {rt.P("fixture.go:39:6 ctrl2_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	b := fString(k)
	sinkString(b.a)
}

var flowVariants = map[string]func(){
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
