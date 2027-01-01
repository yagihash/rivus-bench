package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--type-any-ptr: for each type a flow function and two controls, each of which differs from it in one line.

type AInt struct{ I any }

type BInt struct{ p *CInt }

type CInt struct{ a int }

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	v := &AInt{I: &BInt{p: &CInt{a: 30}}}
	v2 := &AInt{I: &BInt{p: &CInt{a: 30}}}
	s, k := source(), 20
	_, _, _ = v2, s, k
	v.I.(*BInt).p.a = s
	sink(v.I.(*BInt).p.a)
}

func ctrl_int() {rt.P("fixture.go:22:6 ctrl_int")
	v := &AInt{I: &BInt{p: &CInt{a: 30}}}
	v2 := &AInt{I: &BInt{p: &CInt{a: 30}}}
	s, k := source(), 20
	_, _, _ = v2, s, k
	v.I.(*BInt).p.a = s
	sink(v2.I.(*BInt).p.a)
}

func ctrl2_int() {rt.P("fixture.go:31:6 ctrl2_int")
	v := &AInt{I: &BInt{p: &CInt{a: 30}}}
	v2 := &AInt{I: &BInt{p: &CInt{a: 30}}}
	s, k := source(), 20
	_, _, _ = v2, s, k
	v.I.(*BInt).p.a = k
	sink(v.I.(*BInt).p.a)
}

type AString struct{ I any }

type BString struct{ p *CString }

type CString struct{ a string }

func flow_string() {rt.P("fixture.go:46:6 flow_string")
	v := &AString{I: &BString{p: &CString{a: "c30"}}}
	v2 := &AString{I: &BString{p: &CString{a: "c30"}}}
	s, k := sourceString(), "c20"
	_, _, _ = v2, s, k
	v.I.(*BString).p.a = s
	sinkString(v.I.(*BString).p.a)
}

func ctrl_string() {rt.P("fixture.go:55:6 ctrl_string")
	v := &AString{I: &BString{p: &CString{a: "c30"}}}
	v2 := &AString{I: &BString{p: &CString{a: "c30"}}}
	s, k := sourceString(), "c20"
	_, _, _ = v2, s, k
	v.I.(*BString).p.a = s
	sinkString(v2.I.(*BString).p.a)
}

func ctrl2_string() {rt.P("fixture.go:64:6 ctrl2_string")
	v := &AString{I: &BString{p: &CString{a: "c30"}}}
	v2 := &AString{I: &BString{p: &CString{a: "c30"}}}
	s, k := sourceString(), "c20"
	_, _, _ = v2, s, k
	v.I.(*BString).p.a = k
	sinkString(v.I.(*BString).p.a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
