package main

import (
	"example.invalid/rbcalldep/flight"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// dep--do: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	var g flight.Group
	x, _, _ := g.Do("k", func() (any, error) {rt.P("fixture.go:13:23 func-lit")
		return source(), nil
	})
	y, _, _ := g.Do("k2", func() (any, error) {rt.P("fixture.go:16:24 func-lit")
		return 20, nil
	})
	_, _ = x, y
	sink(x.(int))
}

func ctrl_int() {rt.P("fixture.go:23:6 ctrl_int")
	var g flight.Group
	x, _, _ := g.Do("k", func() (any, error) {rt.P("fixture.go:25:23 func-lit")
		return source(), nil
	})
	y, _, _ := g.Do("k2", func() (any, error) {rt.P("fixture.go:28:24 func-lit")
		return 20, nil
	})
	_, _ = x, y
	sink(y.(int))
}

func flow_string() {rt.P("fixture.go:35:6 flow_string")
	var g flight.Group
	x, _, _ := g.Do("k", func() (any, error) {rt.P("fixture.go:37:23 func-lit")
		return sourceString(), nil
	})
	y, _, _ := g.Do("k2", func() (any, error) {rt.P("fixture.go:40:24 func-lit")
		return "c20", nil
	})
	_, _ = x, y
	sinkString(x.(string))
}

func ctrl_string() {rt.P("fixture.go:47:6 ctrl_string")
	var g flight.Group
	x, _, _ := g.Do("k", func() (any, error) {rt.P("fixture.go:49:23 func-lit")
		return sourceString(), nil
	})
	y, _, _ := g.Do("k2", func() (any, error) {rt.P("fixture.go:52:24 func-lit")
		return "c20", nil
	})
	_, _ = x, y
	sinkString(y.(string))
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
