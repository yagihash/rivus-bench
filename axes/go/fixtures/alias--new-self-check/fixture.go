package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// alias--new-self-check: for each type a flow function and its control, which differs from it in one line.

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

func checkInt(o *objInt) {rt.P("fixture.go:20:6 checkInt")
	sink(o.val)
}

func flow_int() {rt.P("fixture.go:24:6 flow_int")
	s := buildInt()
	t := buildInt()
	_ = t
	s.f(source())
	checkInt(s)
}

func ctrl_int() {rt.P("fixture.go:32:6 ctrl_int")
	s := buildInt()
	t := buildInt()
	_ = t
	s.f(source())
	checkInt(t)
}

type objString struct {
	val string
	f   func(string)
}

func buildString() *objString {rt.P("fixture.go:45:6 buildString")
	s := &objString{val: "c20"}
	s.f = func(x string) {rt.P("fixture.go:47:8 func-lit")
		s.val = x
	}
	return s
}

func checkString(o *objString) {rt.P("fixture.go:53:6 checkString")
	sinkString(o.val)
}

func flow_string() {rt.P("fixture.go:57:6 flow_string")
	s := buildString()
	t := buildString()
	_ = t
	s.f(sourceString())
	checkString(s)
}

func ctrl_string() {rt.P("fixture.go:65:6 ctrl_string")
	s := buildString()
	t := buildString()
	_ = t
	s.f(sourceString())
	checkString(t)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
