package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// alias--new-self: for each type a flow function and its control, which differs from it in one line.

type objInt struct {
	val int
	f   func(int)
}

func buildInt() *objInt {rt.P("fixture.go:12:6 buildInt")
	s := &objInt{val: 20}
	s.f = func(x int) {rt.P("fixture.go:14:8 func-lit")
		s.val = x
	}
	return s
}

func flow_int() {rt.P("fixture.go:20:6 flow_int")
	s := buildInt()
	t := buildInt()
	_ = t
	s.f(source())
	sink(s.val)
}

func ctrl_int() {rt.P("fixture.go:28:6 ctrl_int")
	s := buildInt()
	t := buildInt()
	_ = t
	s.f(source())
	sink(t.val)
}

type objString struct {
	val string
	f   func(string)
}

func buildString() *objString {rt.P("fixture.go:41:6 buildString")
	s := &objString{val: "c20"}
	s.f = func(x string) {rt.P("fixture.go:43:8 func-lit")
		s.val = x
	}
	return s
}

func flow_string() {rt.P("fixture.go:49:6 flow_string")
	s := buildString()
	t := buildString()
	_ = t
	s.f(sourceString())
	sinkString(s.val)
}

func ctrl_string() {rt.P("fixture.go:57:6 ctrl_string")
	s := buildString()
	t := buildString()
	_ = t
	s.f(sourceString())
	sinkString(t.val)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
