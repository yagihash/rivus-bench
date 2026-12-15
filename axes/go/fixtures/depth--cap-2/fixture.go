package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// depth--cap-2: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	v := source()
	k := 20
	_, _ = v, k
	f := func() int {rt.P("fixture.go:11:7 func-lit")
		return v
	}
	g := func() int {rt.P("fixture.go:14:7 func-lit")
		return f()
	}
	sink(g())
}

func ctrl_int() {rt.P("fixture.go:20:6 ctrl_int")
	v := source()
	k := 20
	_, _ = v, k
	f := func() int {rt.P("fixture.go:24:7 func-lit")
		return k
	}
	g := func() int {rt.P("fixture.go:27:7 func-lit")
		return f()
	}
	sink(g())
}

func flow_string() {rt.P("fixture.go:33:6 flow_string")
	v := sourceString()
	k := "c20"
	_, _ = v, k
	f := func() string {rt.P("fixture.go:37:7 func-lit")
		return v
	}
	g := func() string {rt.P("fixture.go:40:7 func-lit")
		return f()
	}
	sinkString(g())
}

func ctrl_string() {rt.P("fixture.go:46:6 ctrl_string")
	v := sourceString()
	k := "c20"
	_, _ = v, k
	f := func() string {rt.P("fixture.go:50:7 func-lit")
		return k
	}
	g := func() string {rt.P("fixture.go:53:7 func-lit")
		return f()
	}
	sinkString(g())
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
