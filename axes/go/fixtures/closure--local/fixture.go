package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// closure--local: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	f := func() int {rt.P("fixture.go:8:7 func-lit")
		return source()
	}
	g := func() int {rt.P("fixture.go:11:7 func-lit")
		return 20
	}
	_, _ = f, g
	sink(f())
}

func ctrl_int() {rt.P("fixture.go:18:6 ctrl_int")
	f := func() int {rt.P("fixture.go:19:7 func-lit")
		return source()
	}
	g := func() int {rt.P("fixture.go:22:7 func-lit")
		return 20
	}
	_, _ = f, g
	sink(g())
}

func flow_string() {rt.P("fixture.go:29:6 flow_string")
	f := func() string {rt.P("fixture.go:30:7 func-lit")
		return sourceString()
	}
	g := func() string {rt.P("fixture.go:33:7 func-lit")
		return "c20"
	}
	_, _ = f, g
	sinkString(f())
}

func ctrl_string() {rt.P("fixture.go:40:6 ctrl_string")
	f := func() string {rt.P("fixture.go:41:7 func-lit")
		return sourceString()
	}
	g := func() string {rt.P("fixture.go:44:7 func-lit")
		return "c20"
	}
	_, _ = f, g
	sinkString(g())
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
