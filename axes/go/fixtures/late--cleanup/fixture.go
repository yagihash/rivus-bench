package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// late--cleanup: for each type a flow function and its control, which differs from it in one line.

type boxInt struct{ a int }

func flow_int() {rt.P("fixture.go:9:6 flow_int")
	o, p := &boxInt{a: 20}, &boxInt{a: 20}
	_ = p
	register := func(b *boxInt) func() {rt.P("fixture.go:12:14 func-lit")
		return func() {rt.P("fixture.go:13:10 func-lit")
			sink(b.a)
		}
	}
	cleanup := register(o)
	o.a = source()
	cleanup()
}

func ctrl_int() {rt.P("fixture.go:22:6 ctrl_int")
	o, p := &boxInt{a: 20}, &boxInt{a: 20}
	_ = p
	register := func(b *boxInt) func() {rt.P("fixture.go:25:14 func-lit")
		return func() {rt.P("fixture.go:26:10 func-lit")
			sink(b.a)
		}
	}
	cleanup := register(o)
	p.a = source()
	cleanup()
}

type boxString struct{ a string }

func flow_string() {rt.P("fixture.go:37:6 flow_string")
	o, p := &boxString{a: "c20"}, &boxString{a: "c20"}
	_ = p
	register := func(b *boxString) func() {rt.P("fixture.go:40:14 func-lit")
		return func() {rt.P("fixture.go:41:10 func-lit")
			sinkString(b.a)
		}
	}
	cleanup := register(o)
	o.a = sourceString()
	cleanup()
}

func ctrl_string() {rt.P("fixture.go:50:6 ctrl_string")
	o, p := &boxString{a: "c20"}, &boxString{a: "c20"}
	_ = p
	register := func(b *boxString) func() {rt.P("fixture.go:53:14 func-lit")
		return func() {rt.P("fixture.go:54:10 func-lit")
			sinkString(b.a)
		}
	}
	cleanup := register(o)
	p.a = sourceString()
	cleanup()
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
