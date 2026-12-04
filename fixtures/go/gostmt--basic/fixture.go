package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	done := make(chan struct{})
	rt.G(8); go worker(done)
	<-done
	rt.T(2)
}

func worker(done chan struct{}) {rt.P("fixture.go:13:6 worker")
	rt.T(5)
	if rt.D() {
		rt.T(6)
	}
	close(done)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowSend(ch chan int, v int) {rt.P("fixture.go:23:6 flowSend")
	ch <- v
}

func flow_go_call() {rt.P("fixture.go:27:6 flow_go_call")
	ch := make(chan int)
	a := source()
	u := 20
	_ = u
	rt.G(32); go flowSend(ch, a)
	r := <-ch
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:37:6 ctrl_1")
	ch := make(chan int)
	a := 10
	u := source()
	_ = u
	rt.G(42); go flowSend(ch, a)
	r := <-ch
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_go_call": flow_go_call,
	"ctrl_1": ctrl_1,
}
