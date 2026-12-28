package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// defer--field: for each type a flow function and its control, which differs from it in one line.

type boxInt struct{ a, b int }

func flow_int() {rt.P("fixture.go:9:6 flow_int")
	o := &boxInt{a: 20, b: 20}
	defer func() {rt.P("fixture.go:11:8 func-lit")
		sink(o.a)
	}()
	o.a = source()
}

func ctrl_int() {rt.P("fixture.go:17:6 ctrl_int")
	o := &boxInt{a: 20, b: 20}
	defer func() {rt.P("fixture.go:19:8 func-lit")
		sink(o.a)
	}()
	o.b = source()
}

type boxString struct{ a, b string }

func flow_string() {rt.P("fixture.go:27:6 flow_string")
	o := &boxString{a: "c20", b: "c20"}
	defer func() {rt.P("fixture.go:29:8 func-lit")
		sinkString(o.a)
	}()
	o.a = sourceString()
}

func ctrl_string() {rt.P("fixture.go:35:6 ctrl_string")
	o := &boxString{a: "c20", b: "c20"}
	defer func() {rt.P("fixture.go:37:8 func-lit")
		sinkString(o.a)
	}()
	o.b = sourceString()
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
