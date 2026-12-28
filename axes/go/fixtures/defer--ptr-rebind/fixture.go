package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// defer--ptr-rebind: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	x, y := source(), 20
	_ = x
	p := &y
	defer func() {rt.P("fixture.go:11:8 func-lit")
		sink(*p)
	}()
	p = &x
}

func ctrl_int() {rt.P("fixture.go:17:6 ctrl_int")
	x, y := source(), 20
	_ = x
	p := &y
	defer func() {rt.P("fixture.go:21:8 func-lit")
		sink(*p)
	}()
	p = &y
}

func flow_string() {rt.P("fixture.go:27:6 flow_string")
	x, y := sourceString(), "c20"
	_ = x
	p := &y
	defer func() {rt.P("fixture.go:31:8 func-lit")
		sinkString(*p)
	}()
	p = &x
}

func ctrl_string() {rt.P("fixture.go:37:6 ctrl_string")
	x, y := sourceString(), "c20"
	_ = x
	p := &y
	defer func() {rt.P("fixture.go:41:8 func-lit")
		sinkString(*p)
	}()
	p = &y
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
