package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--type-any-1: for each type a flow function and two controls, each of which differs from it in one line.

type AInt struct{ I any }

type CInt struct{ a int }

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	v := &AInt{I: &CInt{a: 30}}
	v2 := &AInt{I: &CInt{a: 30}}
	s, k := source(), 20
	_, _, _ = v2, s, k
	v.I.(*CInt).a = s
	sink(v.I.(*CInt).a)
}

func ctrl_int() {rt.P("fixture.go:20:6 ctrl_int")
	v := &AInt{I: &CInt{a: 30}}
	v2 := &AInt{I: &CInt{a: 30}}
	s, k := source(), 20
	_, _, _ = v2, s, k
	v.I.(*CInt).a = s
	sink(v2.I.(*CInt).a)
}

func ctrl2_int() {rt.P("fixture.go:29:6 ctrl2_int")
	v := &AInt{I: &CInt{a: 30}}
	v2 := &AInt{I: &CInt{a: 30}}
	s, k := source(), 20
	_, _, _ = v2, s, k
	v.I.(*CInt).a = k
	sink(v.I.(*CInt).a)
}

type AString struct{ I any }

type CString struct{ a string }

func flow_string() {rt.P("fixture.go:42:6 flow_string")
	v := &AString{I: &CString{a: "c30"}}
	v2 := &AString{I: &CString{a: "c30"}}
	s, k := sourceString(), "c20"
	_, _, _ = v2, s, k
	v.I.(*CString).a = s
	sinkString(v.I.(*CString).a)
}

func ctrl_string() {rt.P("fixture.go:51:6 ctrl_string")
	v := &AString{I: &CString{a: "c30"}}
	v2 := &AString{I: &CString{a: "c30"}}
	s, k := sourceString(), "c20"
	_, _, _ = v2, s, k
	v.I.(*CString).a = s
	sinkString(v2.I.(*CString).a)
}

func ctrl2_string() {rt.P("fixture.go:60:6 ctrl2_string")
	v := &AString{I: &CString{a: "c30"}}
	v2 := &AString{I: &CString{a: "c30"}}
	s, k := sourceString(), "c20"
	_, _, _ = v2, s, k
	v.I.(*CString).a = k
	sinkString(v.I.(*CString).a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
