package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// defer--func-var: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	s, t := 20, 20
	_ = t
	f := func() {rt.P("fixture.go:10:7 func-lit")
		sink(s)
	}
	defer f()
	s = source()
}

func ctrl_int() {rt.P("fixture.go:17:6 ctrl_int")
	s, t := 20, 20
	_ = t
	f := func() {rt.P("fixture.go:20:7 func-lit")
		sink(s)
	}
	defer f()
	t = source()
}

func flow_string() {rt.P("fixture.go:27:6 flow_string")
	s, t := "c20", "c20"
	_ = t
	f := func() {rt.P("fixture.go:30:7 func-lit")
		sinkString(s)
	}
	defer f()
	s = sourceString()
}

func ctrl_string() {rt.P("fixture.go:37:6 ctrl_string")
	s, t := "c20", "c20"
	_ = t
	f := func() {rt.P("fixture.go:40:7 func-lit")
		sinkString(s)
	}
	defer f()
	t = sourceString()
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
