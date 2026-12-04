package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// Two receive cases, but only one channel holds a value: the decision says which.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	a := make(chan int, 1)
	b := make(chan int, 1)
	if rt.D() {
		a <- 1
	} else {
		b <- 2
	}
	select {
	case v := <-a:
		rt.T(10 + v)
	case v := <-b:
		rt.T(10 + v)
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_select_recv() {rt.P("fixture.go:26:6 flow_select_recv")
	ch := make(chan int, 1)
	other := make(chan int, 1)
	a := source()
	b := 20
	_ = b
	ch <- a
	r := 0
	select {
	case v := <-ch:
		r = v
	case v := <-other:
		r = v + 1
	}
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:43:6 ctrl_1")
	ch := make(chan int, 1)
	other := make(chan int, 1)
	a := 10
	b := source()
	_ = b
	ch <- a
	r := 0
	select {
	case v := <-ch:
		r = v
	case v := <-other:
		r = v + 1
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_select_recv": flow_select_recv,
	"ctrl_1": ctrl_1,
}
