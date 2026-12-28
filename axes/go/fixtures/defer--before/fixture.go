package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// defer--before: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	s, t := source(), 20
	_ = t
	defer func() {rt.P("fixture.go:10:8 func-lit")
		sink(s)
	}()
	t = 30
}

func ctrl_int() {rt.P("fixture.go:16:6 ctrl_int")
	s, t := source(), 20
	_ = t
	defer func() {rt.P("fixture.go:19:8 func-lit")
		sink(s)
	}()
	s = 30
}

func flow_string() {rt.P("fixture.go:25:6 flow_string")
	s, t := sourceString(), "c20"
	_ = t
	defer func() {rt.P("fixture.go:28:8 func-lit")
		sinkString(s)
	}()
	t = "c30"
}

func ctrl_string() {rt.P("fixture.go:34:6 ctrl_string")
	s, t := sourceString(), "c20"
	_ = t
	defer func() {rt.P("fixture.go:37:8 func-lit")
		sinkString(s)
	}()
	s = "c30"
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
