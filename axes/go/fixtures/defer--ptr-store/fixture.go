package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// defer--ptr-store: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	x, y := 20, 20
	p, q := &x, &y
	_ = q
	defer func() {rt.P("fixture.go:11:8 func-lit")
		sink(*p)
	}()
	*p = source()
}

func ctrl_int() {rt.P("fixture.go:17:6 ctrl_int")
	x, y := 20, 20
	p, q := &x, &y
	_ = q
	defer func() {rt.P("fixture.go:21:8 func-lit")
		sink(*p)
	}()
	*q = source()
}

func flow_string() {rt.P("fixture.go:27:6 flow_string")
	x, y := "c20", "c20"
	p, q := &x, &y
	_ = q
	defer func() {rt.P("fixture.go:31:8 func-lit")
		sinkString(*p)
	}()
	*p = sourceString()
}

func ctrl_string() {rt.P("fixture.go:37:6 ctrl_string")
	x, y := "c20", "c20"
	p, q := &x, &y
	_ = q
	defer func() {rt.P("fixture.go:41:8 func-lit")
		sinkString(*p)
	}()
	*q = sourceString()
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
