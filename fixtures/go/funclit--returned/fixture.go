package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// Each call of counter() makes its own n, and the returned literal keeps it alive.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	a := counter()
	b := counter()
	a()
	if rt.D() {
		a()
	}
	rt.T(10 + b())
	rt.T(10 + a())
}

func counter() func() int {rt.P("fixture.go:18:6 counter")
	n := 0
	return func() int {rt.P("fixture.go:20:9 func-lit")
		n++
		return n
	}
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowCounter(n int) func() int {rt.P("fixture.go:28:6 flowCounter")
	return func() int {rt.P("fixture.go:29:9 func-lit")
		n++
		return n
	}
}

func flow_returned_capture() {rt.P("fixture.go:35:6 flow_returned_capture")
	a := source()
	u := 20
	_ = u
	c := flowCounter(a)
	r := c()
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:44:6 ctrl_1")
	a := 10
	u := source()
	_ = u
	c := flowCounter(a)
	r := c()
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_returned_capture": flow_returned_capture,
	"ctrl_1": ctrl_1,
}
