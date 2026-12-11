package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// closure--call: for each type a flow function and its control, which differs from it in one line.

func captureInt(v int) func() int {rt.P("fixture.go:7:6 captureInt")
	return func() int {rt.P("fixture.go:8:9 func-lit")
		return v
	}
}

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	f := captureInt(source())
	g := captureInt(20)
	_, _ = f, g
	sink(f())
}

func ctrl_int() {rt.P("fixture.go:20:6 ctrl_int")
	f := captureInt(source())
	g := captureInt(20)
	_, _ = f, g
	sink(g())
}

func captureString(v string) func() string {rt.P("fixture.go:27:6 captureString")
	return func() string {rt.P("fixture.go:28:9 func-lit")
		return v
	}
}

func flow_string() {rt.P("fixture.go:33:6 flow_string")
	f := captureString(sourceString())
	g := captureString("c20")
	_, _ = f, g
	sinkString(f())
}

func ctrl_string() {rt.P("fixture.go:40:6 ctrl_string")
	f := captureString(sourceString())
	g := captureString("c20")
	_, _ = f, g
	sinkString(g())
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
