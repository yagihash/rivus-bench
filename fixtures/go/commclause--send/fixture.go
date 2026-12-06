package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The send case is ready when the buffer has room; the decision fills it first.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	ch := make(chan int, 1)
	if rt.D() {
		ch <- 1
	}
	select {
	case ch <- 2:
		rt.T(2)
	default:
		rt.T(3)
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_send_ready() {rt.P("fixture.go:23:6 flow_send_ready")
	ch := make(chan int, 1)
	a := source()
	b := 20
	u := 30
	_ = u
	if rt.D() {
		ch <- b
	}
	select {
	case ch <- a:
	default:
	}
	r := <-ch
	sink(r)
}

func flow_send_full() {rt.P("fixture.go:40:6 flow_send_full")
	ch := make(chan int, 1)
	a := 10
	b := source()
	u := 30
	_ = u
	if rt.D() {
		ch <- b
	}
	select {
	case ch <- a:
	default:
	}
	r := <-ch
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:57:6 ctrl_1")
	ch := make(chan int, 1)
	a := 10
	b := 20
	u := source()
	_ = u
	if rt.D() {
		ch <- b
	}
	select {
	case ch <- a:
	default:
	}
	r := <-ch
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_send_ready": flow_send_ready,
	"flow_send_full": flow_send_full,
	"ctrl_1": ctrl_1,
}
