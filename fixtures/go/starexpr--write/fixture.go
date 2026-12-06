package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

type Counter struct {
	n int
}

// Inc has a pointer receiver (*Counter is a StarExpr in the receiver type): it changes the caller's value.
func (c *Counter) Inc() {rt.P("fixture.go:10:19 Counter.Inc")
	rt.T(5)
	c.n++
}

// Get has a value receiver: it works on a copy.
func (c Counter) Get() int {rt.P("fixture.go:16:18 Counter.Get")
	rt.T(6)
	return c.n
}

func fixture() {rt.P("fixture.go:21:6 fixture")
	rt.T(1)
	x := 1
	p := &x
	q := &x
	if rt.D() {
		*p = 2
	}
	*q += 10
	rt.T(10 + x)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_write_keep() {rt.P("fixture.go:36:6 flow_write_keep")
	x := source()
	u := 30
	_ = u
	p := &x
	if rt.D() {
		*p = 20
	}
	sink(x)
}

func flow_write_store() {rt.P("fixture.go:47:6 flow_write_store")
	x := 10
	u := 30
	_ = u
	p := &x
	if rt.D() {
		*p = source()
	}
	sink(x)
}

func flow_write_keep_string() {rt.P("fixture.go:58:6 flow_write_keep_string")
	x := sourceString()
	u := "c30"
	_ = u
	p := &x
	if rt.D() {
		*p = "c20"
	}
	sinkString(x)
}

func flow_write_store_string() {rt.P("fixture.go:69:6 flow_write_store_string")
	x := "c10"
	u := "c30"
	_ = u
	p := &x
	if rt.D() {
		*p = sourceString()
	}
	sinkString(x)
}

func ctrl_1() {rt.P("fixture.go:80:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	p := &x
	if rt.D() {
		*p = 20
	}
	sink(x)
}

func ctrl_2() {rt.P("fixture.go:91:6 ctrl_2")
	x := "c10"
	u := sourceString()
	_ = u
	p := &x
	if rt.D() {
		*p = "c20"
	}
	sinkString(x)
}

var flowVariants = map[string]func(){
	"flow_write_keep": flow_write_keep,
	"flow_write_store": flow_write_store,
	"flow_write_keep_string": flow_write_keep_string,
	"flow_write_store_string": flow_write_store_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
