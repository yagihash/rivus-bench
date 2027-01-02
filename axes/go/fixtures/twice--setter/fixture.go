package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// twice--setter: for each type a flow function and two controls, each of which differs from it in one line.

type OString struct {
	a string
}

func (b *OString) set(v string) {rt.P("fixture.go:11:19 OString.set")
	b.a = v
}

func fString(b *OString, x string) {rt.P("fixture.go:15:6 fString")
	b.set("p" + x)
	b.set(x)
}

func gString(b *OString, x string) {rt.P("fixture.go:20:6 gString")
	b.set("p" + x)
	b.set("c30")
}

func flow_string() {rt.P("fixture.go:25:6 flow_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	b := &OString{}
	fString(b, s)
	sinkString(b.a)
}

func ctrl_string() {rt.P("fixture.go:33:6 ctrl_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	b := &OString{}
	gString(b, s)
	sinkString(b.a)
}

func ctrl2_string() {rt.P("fixture.go:41:6 ctrl2_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	b := &OString{}
	fString(b, k)
	sinkString(b.a)
}

var flowVariants = map[string]func(){
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
