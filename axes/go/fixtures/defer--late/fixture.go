package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// defer--late: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	s := 20
	defer func(v int) {rt.P("fixture.go:9:8 func-lit")
		sink(s)
	}(s)
	s = source()
}

func ctrl_int() {rt.P("fixture.go:15:6 ctrl_int")
	s := 20
	defer func(v int) {rt.P("fixture.go:17:8 func-lit")
		sink(v)
	}(s)
	s = source()
}

func flow_string() {rt.P("fixture.go:23:6 flow_string")
	s := "c20"
	defer func(v string) {rt.P("fixture.go:25:8 func-lit")
		sinkString(s)
	}(s)
	s = sourceString()
}

func ctrl_string() {rt.P("fixture.go:31:6 ctrl_string")
	s := "c20"
	defer func(v string) {rt.P("fixture.go:33:8 func-lit")
		sinkString(v)
	}(s)
	s = sourceString()
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
