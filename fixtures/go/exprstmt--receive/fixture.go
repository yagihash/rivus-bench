package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A receive used as a statement: the value is dropped; on a closed channel it does not block.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	ch := make(chan int, 1)
	ch <- 1
	<-ch
	if rt.D() {
		ch <- 2
		<-ch
	}
	close(ch)
	<-ch
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_receive_next() {rt.P("fixture.go:22:6 flow_receive_next")
	ch := make(chan int, 2)
	a := 10
	b := source()
	ch <- a
	ch <- b
	<-ch
	r := <-ch
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:33:6 ctrl_1")
	ch := make(chan int, 2)
	a := source()
	b := 20
	ch <- a
	ch <- b
	<-ch
	r := <-ch
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_receive_next": flow_receive_next,
	"ctrl_1": ctrl_1,
}
