package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// default is written first but is taken only when no other clause is ready.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	ch := make(chan int, 1)
	if rt.D() {
		ch <- 1
	}
	select {
	default:
		rt.T(3)
	case v := <-ch:
		rt.T(10 + v)
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_default_ready() {rt.P("fixture.go:23:6 flow_default_ready")
	ch := make(chan int, 1)
	a := source()
	b := 20
	u := 30
	_ = u
	if rt.D() {
		ch <- a
	}
	r := 0
	select {
	default:
		r = b
	case v := <-ch:
		r = v
	}
	sink(r)
}

func flow_default_taken() {rt.P("fixture.go:42:6 flow_default_taken")
	ch := make(chan int, 1)
	a := 10
	b := source()
	u := 30
	_ = u
	if rt.D() {
		ch <- a
	}
	r := 0
	select {
	default:
		r = b
	case v := <-ch:
		r = v
	}
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:61:6 ctrl_1")
	ch := make(chan int, 1)
	a := 10
	b := 20
	u := source()
	_ = u
	if rt.D() {
		ch <- a
	}
	r := 0
	select {
	default:
		r = b
	case v := <-ch:
		r = v
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_default_ready": flow_default_ready,
	"flow_default_taken": flow_default_taken,
	"ctrl_1": ctrl_1,
}
