package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// defer--early-return: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	s := 20
	defer func() {rt.P("fixture.go:9:8 func-lit")
		sink(s)
	}()
	s = source()
	if rt.D() {
		return
	}
	s = 30
}

func ctrl_int() {rt.P("fixture.go:19:6 ctrl_int")
	s := 20
	defer func() {rt.P("fixture.go:21:8 func-lit")
		sink(s)
	}()
	s = source()
	if rt.D() {
		_ = s
	}
	s = 30
}

func flow_string() {rt.P("fixture.go:31:6 flow_string")
	s := "c20"
	defer func() {rt.P("fixture.go:33:8 func-lit")
		sinkString(s)
	}()
	s = sourceString()
	if rt.D() {
		return
	}
	s = "c30"
}

func ctrl_string() {rt.P("fixture.go:43:6 ctrl_string")
	s := "c20"
	defer func() {rt.P("fixture.go:45:8 func-lit")
		sinkString(s)
	}()
	s = sourceString()
	if rt.D() {
		_ = s
	}
	s = "c30"
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
