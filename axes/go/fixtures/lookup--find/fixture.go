package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// lookup--find: for each type a flow function and its control, which differs from it in one line.

type entInt struct {
	key string
	v   int
}

func findInt(es []entInt, want string) int {rt.P("fixture.go:12:6 findInt")
	for _, e := range es {
		if e.key == want {
			return e.v
		}
	}
	return 30
}

func flow_int() {rt.P("fixture.go:21:6 flow_int")
	es := []entInt{{"a", source()}, {"b", 20}}
	sink(findInt(es, "a"))
}

func ctrl_int() {rt.P("fixture.go:26:6 ctrl_int")
	es := []entInt{{"a", source()}, {"b", 20}}
	sink(findInt(es, "b"))
}

type entString struct {
	key string
	v   string
}

func findString(es []entString, want string) string {rt.P("fixture.go:36:6 findString")
	for _, e := range es {
		if e.key == want {
			return e.v
		}
	}
	return "c30"
}

func flow_string() {rt.P("fixture.go:45:6 flow_string")
	es := []entString{{"a", sourceString()}, {"b", "c20"}}
	sinkString(findString(es, "a"))
}

func ctrl_string() {rt.P("fixture.go:50:6 ctrl_string")
	es := []entString{{"a", sourceString()}, {"b", "c20"}}
	sinkString(findString(es, "b"))
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
