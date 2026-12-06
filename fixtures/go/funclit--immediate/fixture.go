package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A function literal called where it is written.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	func() {rt.P("fixture.go:8:2 func-lit")
		rt.T(2)
	}()
	if rt.D() {
		func() {rt.P("fixture.go:12:3 func-lit")
			rt.T(3)
		}()
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_immediate_arg() {rt.P("fixture.go:21:6 flow_immediate_arg")
	x := source()
	k := 20
	u := 30
	_ = u
	r := func(n int) int {rt.P("fixture.go:26:7 func-lit")
		return n + k
	}(x)
	sink(r)
}

func flow_immediate_capture() {rt.P("fixture.go:32:6 flow_immediate_capture")
	x := 10
	k := source()
	u := 30
	_ = u
	r := func(n int) int {rt.P("fixture.go:37:7 func-lit")
		return n + k
	}(x)
	sink(r)
}

func flow_immediate_arg_string() {rt.P("fixture.go:43:6 flow_immediate_arg_string")
	x := sourceString()
	k := "c20"
	u := "c30"
	_ = u
	r := func(n string) string {rt.P("fixture.go:48:7 func-lit")
		return n + k
	}(x)
	sinkString(r)
}

func flow_immediate_capture_string() {rt.P("fixture.go:54:6 flow_immediate_capture_string")
	x := "c10"
	k := sourceString()
	u := "c30"
	_ = u
	r := func(n string) string {rt.P("fixture.go:59:7 func-lit")
		return n + k
	}(x)
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:65:6 ctrl_1")
	x := 10
	k := 20
	u := source()
	_ = u
	r := func(n int) int {rt.P("fixture.go:70:7 func-lit")
		return n + k
	}(x)
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:76:6 ctrl_2")
	x := "c10"
	k := "c20"
	u := sourceString()
	_ = u
	r := func(n string) string {rt.P("fixture.go:81:7 func-lit")
		return n + k
	}(x)
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_immediate_arg": flow_immediate_arg,
	"flow_immediate_capture": flow_immediate_capture,
	"flow_immediate_arg_string": flow_immediate_arg_string,
	"flow_immediate_capture_string": flow_immediate_capture_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
