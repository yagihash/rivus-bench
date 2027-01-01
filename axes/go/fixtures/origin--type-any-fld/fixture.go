package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--type-any-fld: for each type a flow function and two controls, each of which differs from it in one line.

type VInt struct{ a, b int }

type BInt struct{ v VInt }

type AInt struct{ I any }

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	w := &AInt{}
	w.I = &BInt{}
	s, k := source(), 20
	_, _ = s, k
	w.I.(*BInt).v.a = s
	sink(w.I.(*BInt).v.a)
}

func ctrl_int() {rt.P("fixture.go:22:6 ctrl_int")
	w := &AInt{}
	w.I = &BInt{}
	s, k := source(), 20
	_, _ = s, k
	w.I.(*BInt).v.a = s
	sink(w.I.(*BInt).v.b)
}

func ctrl2_int() {rt.P("fixture.go:31:6 ctrl2_int")
	w := &AInt{}
	w.I = &BInt{}
	s, k := source(), 20
	_, _ = s, k
	w.I.(*BInt).v.a = k
	sink(w.I.(*BInt).v.a)
}

type VString struct{ a, b string }

type BString struct{ v VString }

type AString struct{ I any }

func flow_string() {rt.P("fixture.go:46:6 flow_string")
	w := &AString{}
	w.I = &BString{}
	s, k := sourceString(), "c20"
	_, _ = s, k
	w.I.(*BString).v.a = s
	sinkString(w.I.(*BString).v.a)
}

func ctrl_string() {rt.P("fixture.go:55:6 ctrl_string")
	w := &AString{}
	w.I = &BString{}
	s, k := sourceString(), "c20"
	_, _ = s, k
	w.I.(*BString).v.a = s
	sinkString(w.I.(*BString).v.b)
}

func ctrl2_string() {rt.P("fixture.go:64:6 ctrl2_string")
	w := &AString{}
	w.I = &BString{}
	s, k := sourceString(), "c20"
	_, _ = s, k
	w.I.(*BString).v.a = k
	sinkString(w.I.(*BString).v.a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
