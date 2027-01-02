package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// twice--ptrfld: for each type a flow function and two controls, each of which differs from it in one line.

type OString struct {
	a string
}

type HString struct {
	o *OString
}

func fString(h *HString, x string) {rt.P("fixture.go:15:6 fString")
	h.o.a = "p" + x
	h.o.a = x
}

func gString(h *HString, x string) {rt.P("fixture.go:20:6 gString")
	h.o.a = "p" + x
	h.o.a = "c30"
}

func flow_string() {rt.P("fixture.go:25:6 flow_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	h := &HString{o: &OString{}}
	fString(h, s)
	sinkString(h.o.a)
}

func ctrl_string() {rt.P("fixture.go:33:6 ctrl_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	h := &HString{o: &OString{}}
	gString(h, s)
	sinkString(h.o.a)
}

func ctrl2_string() {rt.P("fixture.go:41:6 ctrl2_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	h := &HString{o: &OString{}}
	fString(h, k)
	sinkString(h.o.a)
}

var flowVariants = map[string]func(){
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
