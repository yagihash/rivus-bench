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

func flow_buffered_first_string() {rt.P("fixture.go:33:6 flow_buffered_first_string")
	ch := make(chan string, 2)
	a := sourceString()
	b := "c20"
	ch <- a
	ch <- b
	r := <-ch
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:43:6 ctrl_1")
	ch := make(chan int, 2)
	a := 10
	b := source()
	ch <- a
	ch <- b
	r := <-ch
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:53:6 ctrl_2")
	ch := make(chan string, 2)
	a := "c10"
	b := sourceString()
	ch <- a
	ch <- b
	r := <-ch
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_buffered_first": flow_buffered_first,
	"flow_buffered_first_string": flow_buffered_first_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
