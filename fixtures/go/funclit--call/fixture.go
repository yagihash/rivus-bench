package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A function literal is a value: it runs when it is called, not where it is written.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	f := func(n int) int {rt.P("fixture.go:8:7 func-lit")
		rt.T(10 + n)
		return n * 2
	}
	rt.T(2)
	a := f(1)
	if rt.D() {
		a = f(a)
	}
	rt.T(20 + a)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_call_store() {rt.P("fixture.go:22:6 flow_call_store")
	x := 20
	set := func(n int) {rt.P("fixture.go:24:9 func-lit")
		x = n
	}
	n := source()
	u := 30
	_ = u
	set(n)
	sink(x)
}

func flow_call_store_string() {rt.P("fixture.go:34:6 flow_call_store_string")
	x := "c20"
	set := func(n string) {rt.P("fixture.go:36:9 func-lit")
		x = n
	}
	n := sourceString()
	u := "c30"
	_ = u
	set(n)
	sinkString(x)
}

func ctrl_1() {rt.P("fixture.go:46:6 ctrl_1")
	x := 20
	set := func(n int) {rt.P("fixture.go:48:9 func-lit")
		x = n
	}
	n := 10
	u := source()
	_ = u
	set(n)
	sink(x)
}

func ctrl_2() {rt.P("fixture.go:58:6 ctrl_2")
	x := "c20"
	set := func(n string) {rt.P("fixture.go:60:9 func-lit")
		x = n
	}
	n := "c10"
	u := sourceString()
	_ = u
	set(n)
	sinkString(x)
}

var flowVariants = map[string]func(){
	"flow_call_store": flow_call_store,
	"flow_call_store_string": flow_call_store_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
