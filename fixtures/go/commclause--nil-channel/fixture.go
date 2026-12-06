package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A case on a nil channel is never ready, so the other case is the one that runs.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	var none chan int
	ch := make(chan int, 1)
	ch <- 1
	select {
	case v := <-none:
		rt.T(10 + v)
	case v := <-ch:
		rt.T(20 + v)
		if rt.D() {
			rt.T(3)
		}
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_nil_other() {rt.P("fixture.go:25:6 flow_nil_other")
	var none chan int
	ch := make(chan int, 1)
	a := source()
	ch <- a
	r := 0
	select {
	case v := <-none:
		r = v + 20
	case v := <-ch:
		r = v
	}
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:40:6 ctrl_1")
	var none chan int
	ch := make(chan int, 1)
	a := 10
	ch <- a
	r := 0
	select {
	case v := <-none:
		r = v + source()
	case v := <-ch:
		r = v
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_nil_other": flow_nil_other,
	"ctrl_1": ctrl_1,
}
