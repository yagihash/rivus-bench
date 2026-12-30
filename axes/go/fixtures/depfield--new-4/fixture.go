package main

import (
	"example.invalid/rbstoredep/new4"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// depfield--new-4: for each type a flow function and two controls, each of which differs from it in one line.

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	s, k := source(), 20
	c := new4.NewInt(s, k)
	c2 := new4.NewInt(k, k)
	_, _ = c, c2
	sink(c.Addr())
}

func ctrl_int() {rt.P("fixture.go:19:6 ctrl_int")
	s, k := source(), 20
	c := new4.NewInt(k, s)
	c2 := new4.NewInt(k, k)
	_, _ = c, c2
	sink(c.Addr())
}

func ctrl2_int() {rt.P("fixture.go:27:6 ctrl2_int")
	s, k := source(), 20
	c := new4.NewInt(s, k)
	c2 := new4.NewInt(k, k)
	_, _ = c, c2
	sink(c2.Addr())
}

func flow_string() {rt.P("fixture.go:35:6 flow_string")
	s, k := sourceString(), "c20"
	c := new4.NewString(s, k)
	c2 := new4.NewString(k, k)
	_, _ = c, c2
	sinkString(c.Addr())
}

func ctrl_string() {rt.P("fixture.go:43:6 ctrl_string")
	s, k := sourceString(), "c20"
	c := new4.NewString(k, s)
	c2 := new4.NewString(k, k)
	_, _ = c, c2
	sinkString(c.Addr())
}

func ctrl2_string() {rt.P("fixture.go:51:6 ctrl2_string")
	s, k := sourceString(), "c20"
	c := new4.NewString(s, k)
	c2 := new4.NewString(k, k)
	_, _ = c, c2
	sinkString(c2.Addr())
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
