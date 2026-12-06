package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A closure captures the variable, not its value: the call sees the change made after the literal.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	x := 1
	show := func() {rt.P("fixture.go:9:10 func-lit")
		rt.T(10 + x)
	}
	x = 2
	if rt.D() {
		x = 3
	}
	show()
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_capture_by_reference() {rt.P("fixture.go:22:6 flow_capture_by_reference")
	x := 10
	f := func() int {rt.P("fixture.go:24:7 func-lit")
		return x
	}
	x = source()
	u := 30
	_ = u
	r := f()
	sink(r)
}

func flow_capture_by_reference_string() {rt.P("fixture.go:34:6 flow_capture_by_reference_string")
	x := "c10"
	f := func() string {rt.P("fixture.go:36:7 func-lit")
		return x
	}
	x = sourceString()
	u := "c30"
	_ = u
	r := f()
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:46:6 ctrl_1")
	x := source()
	f := func() int {rt.P("fixture.go:48:7 func-lit")
		return x
	}
	x = 20
	u := 30
	_ = u
	r := f()
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:58:6 ctrl_2")
	x := sourceString()
	f := func() string {rt.P("fixture.go:60:7 func-lit")
		return x
	}
	x = "c20"
	u := "c30"
	_ = u
	r := f()
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_capture_by_reference": flow_capture_by_reference,
	"flow_capture_by_reference_string": flow_capture_by_reference_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
