package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--ctor-method: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

type AInt struct{ o *objInt }

func newAInt(o *objInt) *AInt {rt.P("fixture.go:11:6 newAInt")
	return &AInt{o}
}

type FInt struct{}

func (f *FInt) NewA(o *objInt) *AInt {rt.P("fixture.go:17:16 FInt.NewA")
	return newAInt(o)
}

func flow_int() {rt.P("fixture.go:21:6 flow_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	f := &FInt{}
	b := f.NewA(o)
	b.o.a = s
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:32:6 ctrl_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	f := &FInt{}
	b := f.NewA(o)
	b.o.a = s
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:43:6 ctrl2_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	f := &FInt{}
	b := f.NewA(o)
	b.o.a = k
	sink(o.a)
}

type objString struct{ a string }

type AString struct{ o *objString }

func newAString(o *objString) *AString {rt.P("fixture.go:58:6 newAString")
	return &AString{o}
}

type FString struct{}

func (f *FString) NewA(o *objString) *AString {rt.P("fixture.go:64:19 FString.NewA")
	return newAString(o)
}

func flow_string() {rt.P("fixture.go:68:6 flow_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	f := &FString{}
	b := f.NewA(o)
	b.o.a = s
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:79:6 ctrl_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	f := &FString{}
	b := f.NewA(o)
	b.o.a = s
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:90:6 ctrl2_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	f := &FString{}
	b := f.NewA(o)
	b.o.a = k
	sinkString(o.a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
