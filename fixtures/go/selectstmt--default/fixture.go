package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// Nothing is ready unless the decision put a value into ch; then the receive is the only
// ready case and default is not taken.
func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
	ch := make(chan int, 1)
	if rt.D() {
		ch <- 1
	}
	select {
	case v := <-ch:
		rt.T(10 + v)
	default:
		rt.T(3)
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_select_default() {rt.P("fixture.go:24:6 flow_select_default")
	ch := make(chan int, 1)
	a := source()
	u := 20
	_ = u
	if rt.D() {
		ch <- a
	}
	r := 0
	select {
	case v := <-ch:
		r = v
	default:
		r = -5
	}
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:42:6 ctrl_1")
	ch := make(chan int, 1)
	a := 10
	u := source()
	_ = u
	if rt.D() {
		ch <- a
	}
	r := 0
	select {
	case v := <-ch:
		r = v
	default:
		r = -5
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_select_default": flow_select_default,
	"ctrl_1": ctrl_1,
}
