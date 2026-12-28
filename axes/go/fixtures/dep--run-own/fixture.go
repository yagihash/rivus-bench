package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// dep--run-own: for each type a flow function and its control, which differs from it in one line.

func RunInt(fn func() int) int {rt.P("fixture.go:7:6 RunInt")
	return fn()
}

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	c, d := source(), 20
	_, _ = c, d
	sink(RunInt(func() int {rt.P("fixture.go:14:14 func-lit")
		return c
	}))
}

func ctrl_int() {rt.P("fixture.go:19:6 ctrl_int")
	c, d := source(), 20
	_, _ = c, d
	sink(RunInt(func() int {rt.P("fixture.go:22:14 func-lit")
		return d
	}))
}

func RunString(fn func() string) string {rt.P("fixture.go:27:6 RunString")
	return fn()
}

func flow_string() {rt.P("fixture.go:31:6 flow_string")
	c, d := sourceString(), "c20"
	_, _ = c, d
	sinkString(RunString(func() string {rt.P("fixture.go:34:23 func-lit")
		return c
	}))
}

func ctrl_string() {rt.P("fixture.go:39:6 ctrl_string")
	c, d := sourceString(), "c20"
	_, _ = c, d
	sinkString(RunString(func() string {rt.P("fixture.go:42:23 func-lit")
		return d
	}))
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
