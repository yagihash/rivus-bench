package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A send into a buffered channel does not wait; the values come out in the order they
// went in.
func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
	ch := make(chan int, 2)
	ch <- 1
	if rt.D() {
		ch <- 2
	}
	rt.T(2)
	for len(ch) > 0 {
		rt.T(10 + <-ch)
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_buffered_first() {rt.P("fixture.go:23:6 flow_buffered_first")
	ch := make(chan int, 2)
	a := source()
	b := 20
	ch <- a
	ch <- b
	r := <-ch
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:33:6 ctrl_1")
	ch := make(chan int, 2)
	a := 10
	b := source()
	ch <- a
	ch <- b
	r := <-ch
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_buffered_first": flow_buffered_first,
	"ctrl_1": ctrl_1,
}
