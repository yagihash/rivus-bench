package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// depth--cap-1: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	v := source()
	k := 20
	_, _ = v, k
	f := func() int {rt.P("fixture.go:11:7 func-lit")
		return v
	}
	sink(f())
}

func ctrl_int() {rt.P("fixture.go:17:6 ctrl_int")
	v := source()
	k := 20
	_, _ = v, k
	f := func() int {rt.P("fixture.go:21:7 func-lit")
		return k
	}
	sink(f())
}

func flow_string() {rt.P("fixture.go:27:6 flow_string")
	v := sourceString()
	k := "c20"
	_, _ = v, k
	f := func() string {rt.P("fixture.go:31:7 func-lit")
		return v
	}
	sinkString(f())
}

func ctrl_string() {rt.P("fixture.go:37:6 ctrl_string")
	v := sourceString()
	k := "c20"
	_, _ = v, k
	f := func() string {rt.P("fixture.go:41:7 func-lit")
		return k
	}
	sinkString(f())
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
