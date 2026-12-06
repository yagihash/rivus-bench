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
	var p *int
	if rt.D() {
		p = &x
	}
	// *p on a nil pointer panics: the run ends in the panic.
	rt.T(10 + *p)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_read_first() {rt.P("fixture.go:35:6 flow_read_first")
	x := source()
	y := 20
	u := 30
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	sink(r)
}

func flow_read_second() {rt.P("fixture.go:48:6 flow_read_second")
	x := 10
	y := source()
	u := 30
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	sink(r)
}

func flow_read_first_string() {rt.P("fixture.go:61:6 flow_read_first_string")
	x := sourceString()
	y := "c20"
	u := "c30"
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	sinkString(r)
}

func flow_read_second_string() {rt.P("fixture.go:74:6 flow_read_second_string")
	x := "c10"
	y := sourceString()
	u := "c30"
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:87:6 ctrl_1")
	x := 10
	y := 20
	u := source()
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:100:6 ctrl_2")
	x := "c10"
	y := "c20"
	u := sourceString()
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_read_first": flow_read_first,
	"flow_read_second": flow_read_second,
	"flow_read_first_string": flow_read_first_string,
	"flow_read_second_string": flow_read_second_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
