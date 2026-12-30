package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--ctor-opts: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

type AInt struct{ o *objInt }

type OptInt func(*AInt)

func withInt(o *objInt) OptInt {rt.P("fixture.go:13:6 withInt")
	return func(a *AInt) {rt.P("fixture.go:14:9 func-lit")
		a.o = o
	}
}

func buildInt(os ...OptInt) *AInt {rt.P("fixture.go:19:6 buildInt")
	a := &AInt{}
	for _, f := range os {
		f(a)
	}
	return a
}

func flow_int() {rt.P("fixture.go:27:6 flow_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	buildInt(withInt(o)).o.a = s
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:36:6 ctrl_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	buildInt(withInt(o)).o.a = s
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:45:6 ctrl2_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	buildInt(withInt(o)).o.a = k
	sink(o.a)
}

type objString struct{ a string }

type AString struct{ o *objString }

type OptString func(*AString)

func withString(o *objString) OptString {rt.P("fixture.go:60:6 withString")
	return func(a *AString) {rt.P("fixture.go:61:9 func-lit")
		a.o = o
	}
}

func buildString(os ...OptString) *AString {rt.P("fixture.go:66:6 buildString")
	a := &AString{}
	for _, f := range os {
		f(a)
	}
	return a
}

func flow_string() {rt.P("fixture.go:74:6 flow_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	buildString(withString(o)).o.a = s
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:83:6 ctrl_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	buildString(withString(o)).o.a = s
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:92:6 ctrl2_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	buildString(withString(o)).o.a = k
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
