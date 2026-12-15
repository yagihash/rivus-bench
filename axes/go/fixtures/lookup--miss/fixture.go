package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// lookup--miss: for each type a flow function and its control, which differs from it in one line.

type entInt struct {
	key string
	v   int
}

func lookupInt(es []entInt, want string) (int, bool) {rt.P("fixture.go:12:6 lookupInt")
	for _, e := range es {
		if e.key == want {
			return e.v, true
		}
	}
	return 30, false
}

func flow_int() {rt.P("fixture.go:21:6 flow_int")
	es := []entInt{{"a", source()}}
	v, ok := lookupInt(es, "a")
	if !ok {
		v = 20
	}
	sink(v)
}

func ctrl_int() {rt.P("fixture.go:30:6 ctrl_int")
	es := []entInt{{"a", source()}}
	v, ok := lookupInt(es, "z")
	if !ok {
		v = 20
	}
	sink(v)
}

type entString struct {
	key string
	v   string
}

func lookupString(es []entString, want string) (string, bool) {rt.P("fixture.go:44:6 lookupString")
	for _, e := range es {
		if e.key == want {
			return e.v, true
		}
	}
	return "c30", false
}

func flow_string() {rt.P("fixture.go:53:6 flow_string")
	es := []entString{{"a", sourceString()}}
	v, ok := lookupString(es, "a")
	if !ok {
		v = "c20"
	}
	sinkString(v)
}

func ctrl_string() {rt.P("fixture.go:62:6 ctrl_string")
	es := []entString{{"a", sourceString()}}
	v, ok := lookupString(es, "z")
	if !ok {
		v = "c20"
	}
	sinkString(v)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
