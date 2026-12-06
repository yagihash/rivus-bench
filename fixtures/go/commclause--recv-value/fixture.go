package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	ch := make(chan int, 1)
	ch <- 1
	select {
	case v := <-ch:
		rt.T(10 + v)
		if rt.D() {
			rt.T(3)
		}
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_recv_value() {rt.P("fixture.go:21:6 flow_recv_value")
	ch := make(chan int, 1)
	a := source()
	u := 20
	_ = u
	ch <- a
	r := 0
	select {
	case v := <-ch:
		r = v
	}
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:35:6 ctrl_1")
	ch := make(chan int, 1)
	a := 10
	u := source()
	_ = u
	ch <- a
	r := 0
	select {
	case v := <-ch:
		r = v
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_recv_value": flow_recv_value,
	"ctrl_1": ctrl_1,
}
