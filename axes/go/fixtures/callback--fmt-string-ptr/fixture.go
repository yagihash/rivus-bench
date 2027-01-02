package main

import (
	"fmt"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// callback--fmt-string-ptr: for each type a flow function and two controls, each of which differs from it in one line.

type MInt struct{ a, b int }

func (m *MInt) String() string {rt.P("fixture.go:13:16 MInt.String")
	sink(m.a)
	return ""
}

func flow_int() {rt.P("fixture.go:18:6 flow_int")
	s, k := source(), 20
	_, _ = s, k
	_ = fmt.Sprint(&MInt{s, k})
}

func ctrl_int() {rt.P("fixture.go:24:6 ctrl_int")
	s, k := source(), 20
	_, _ = s, k
	_ = fmt.Sprint(&MInt{k, s})
}

func ctrl2_int() {rt.P("fixture.go:30:6 ctrl2_int")
	s, k := source(), 20
	_, _ = s, k
	_ = fmt.Sprint(&MInt{k, k})
}

type MString struct{ a, b string }

func (m *MString) String() string {rt.P("fixture.go:38:19 MString.String")
	sinkString(m.a)
	return ""
}

func flow_string() {rt.P("fixture.go:43:6 flow_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	_ = fmt.Sprint(&MString{s, k})
}

func ctrl_string() {rt.P("fixture.go:49:6 ctrl_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	_ = fmt.Sprint(&MString{k, s})
}

func ctrl2_string() {rt.P("fixture.go:55:6 ctrl2_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	_ = fmt.Sprint(&MString{k, k})
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
