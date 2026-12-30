package main

import (
	"example.invalid/rbstoredep/emit3"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// depfield--emit-3: for each type a flow function and two controls, each of which differs from it in one line.

func reportInt(v int) {rt.P("fixture.go:11:6 reportInt")
	sink(v)
}

func flow_int() {rt.P("fixture.go:15:6 flow_int")
	s, k := source(), 20
	c, c2 := emit3.NewInt(reportInt), emit3.NewInt(reportInt)
	c.Configure(s, k)
	c2.Configure(k, k)
	c.Flush()
}

func ctrl_int() {rt.P("fixture.go:23:6 ctrl_int")
	s, k := source(), 20
	c, c2 := emit3.NewInt(reportInt), emit3.NewInt(reportInt)
	c.Configure(k, s)
	c2.Configure(k, k)
	c.Flush()
}

func ctrl2_int() {rt.P("fixture.go:31:6 ctrl2_int")
	s, k := source(), 20
	c, c2 := emit3.NewInt(reportInt), emit3.NewInt(reportInt)
	c.Configure(s, k)
	c2.Configure(k, k)
	c2.Flush()
}

func reportString(v string) {rt.P("fixture.go:39:6 reportString")
	sinkString(v)
}

func flow_string() {rt.P("fixture.go:43:6 flow_string")
	s, k := sourceString(), "c20"
	c, c2 := emit3.NewString(reportString), emit3.NewString(reportString)
	c.Configure(s, k)
	c2.Configure(k, k)
	c.Flush()
}

func ctrl_string() {rt.P("fixture.go:51:6 ctrl_string")
	s, k := sourceString(), "c20"
	c, c2 := emit3.NewString(reportString), emit3.NewString(reportString)
	c.Configure(k, s)
	c2.Configure(k, k)
	c.Flush()
}

func ctrl2_string() {rt.P("fixture.go:59:6 ctrl2_string")
	s, k := sourceString(), "c20"
	c, c2 := emit3.NewString(reportString), emit3.NewString(reportString)
	c.Configure(s, k)
	c2.Configure(k, k)
	c2.Flush()
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
