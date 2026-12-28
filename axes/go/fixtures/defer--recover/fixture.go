package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// defer--recover: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	defer func() {rt.P("fixture.go:8:8 func-lit")
		r := recover()
		sink(r.(int))
	}()
	s, t := source(), 20
	_, _ = s, t
	panic(s)
}

func ctrl_int() {rt.P("fixture.go:17:6 ctrl_int")
	defer func() {rt.P("fixture.go:18:8 func-lit")
		r := recover()
		sink(r.(int))
	}()
	s, t := source(), 20
	_, _ = s, t
	panic(t)
}

func flow_string() {rt.P("fixture.go:27:6 flow_string")
	defer func() {rt.P("fixture.go:28:8 func-lit")
		r := recover()
		sinkString(r.(string))
	}()
	s, t := sourceString(), "c20"
	_, _ = s, t
	panic(s)
}

func ctrl_string() {rt.P("fixture.go:37:6 ctrl_string")
	defer func() {rt.P("fixture.go:38:8 func-lit")
		r := recover()
		sinkString(r.(string))
	}()
	s, t := sourceString(), "c20"
	_, _ = s, t
	panic(t)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
