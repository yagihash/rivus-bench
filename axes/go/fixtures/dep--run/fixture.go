package main

import (
	"example.invalid/rbcalldep/lane"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// dep--run: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	c, d := source(), 20
	_, _ = c, d
	sink(lane.RunInt(func() int {rt.P("fixture.go:14:19 func-lit")
		return c
	}))
}

func ctrl_int() {rt.P("fixture.go:19:6 ctrl_int")
	c, d := source(), 20
	_, _ = c, d
	sink(lane.RunInt(func() int {rt.P("fixture.go:22:19 func-lit")
		return d
	}))
}

func flow_string() {rt.P("fixture.go:27:6 flow_string")
	c, d := sourceString(), "c20"
	_, _ = c, d
	sinkString(lane.RunString(func() string {rt.P("fixture.go:30:28 func-lit")
		return c
	}))
}

func ctrl_string() {rt.P("fixture.go:35:6 ctrl_string")
	c, d := sourceString(), "c20"
	_, _ = c, d
	sinkString(lane.RunString(func() string {rt.P("fixture.go:38:28 func-lit")
		return d
	}))
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
