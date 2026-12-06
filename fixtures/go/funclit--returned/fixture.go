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

func flowCounter_flow_returned_capture(n int) func() int {rt.P("fixture.go:28:6 flowCounter_flow_returned_capture")
	return func() int {rt.P("fixture.go:29:9 func-lit")
		n += 0
		return n
	}
}

func flow_returned_capture() {rt.P("fixture.go:35:6 flow_returned_capture")
	a := source()
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture(a)
	r := c()
	sink(r)
}

func flowCounter_flow_returned_capture_string(n string) func() string {rt.P("fixture.go:44:6 flowCounter_flow_returned_capture_string")
	return func() string {rt.P("fixture.go:45:9 func-lit")
		n += ""
		return n
	}
}

func flow_returned_capture_string() {rt.P("fixture.go:51:6 flow_returned_capture_string")
	a := sourceString()
	u := "c20"
	_ = u
	c := flowCounter_flow_returned_capture_string(a)
	r := c()
	sinkString(r)
}

func flowCounter_ctrl_1(n int) func() int {rt.P("fixture.go:60:6 flowCounter_ctrl_1")
	return func() int {rt.P("fixture.go:61:9 func-lit")
		n += 0
		return n
	}
}

func ctrl_1() {rt.P("fixture.go:67:6 ctrl_1")
	a := 10
	u := source()
	_ = u
	c := flowCounter_ctrl_1(a)
	r := c()
	sink(r)
}

func flowCounter_ctrl_2(n string) func() string {rt.P("fixture.go:76:6 flowCounter_ctrl_2")
	return func() string {rt.P("fixture.go:77:9 func-lit")
		n += ""
		return n
	}
}

func ctrl_2() {rt.P("fixture.go:83:6 ctrl_2")
	a := "c10"
	u := sourceString()
	_ = u
	c := flowCounter_ctrl_2(a)
	r := c()
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_returned_capture": flow_returned_capture,
	"flow_returned_capture_string": flow_returned_capture_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
