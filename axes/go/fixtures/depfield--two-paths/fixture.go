package main

import (
	"example.invalid/rbstoredep/twopaths"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// depfield--two-paths: for each type a flow function and two controls, each of which differs from it in one line.

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	s, k := source(), 20
	c, c2 := twopaths.NewInt(), twopaths.NewInt()
	c.Configure(s, k)
	c2.Configure(k, k)
	sink(c.Addr())
}

func ctrl_int() {rt.P("fixture.go:19:6 ctrl_int")
	s, k := source(), 20
	c, c2 := twopaths.NewInt(), twopaths.NewInt()
	c.Configure(k, s)
	c2.Configure(k, k)
	sink(c.Addr())
}

func ctrl2_int() {rt.P("fixture.go:27:6 ctrl2_int")
	s, k := source(), 20
	c, c2 := twopaths.NewInt(), twopaths.NewInt()
	c.Configure(s, k)
	c2.Configure(k, k)
	sink(c2.Addr())
}

func flow_string() {rt.P("fixture.go:35:6 flow_string")
	s, k := sourceString(), "c20"
	c, c2 := twopaths.NewString(), twopaths.NewString()
	c.Configure(s, k)
	c2.Configure(k, k)
	sinkString(c.Addr())
}

func ctrl_string() {rt.P("fixture.go:43:6 ctrl_string")
	s, k := sourceString(), "c20"
	c, c2 := twopaths.NewString(), twopaths.NewString()
	c.Configure(k, s)
	c2.Configure(k, k)
	sinkString(c.Addr())
}

func ctrl2_string() {rt.P("fixture.go:51:6 ctrl2_string")
	s, k := sourceString(), "c20"
	c, c2 := twopaths.NewString(), twopaths.NewString()
	c.Configure(s, k)
	c2.Configure(k, k)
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
