package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A send clause on an unbuffered channel is ready only once a goroutine is receiving, so
// select waits for it. The receiver makes its mark before it receives, none after.
func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
	ch := make(chan int)
	done := make(chan struct{})
	go receiver(ch, done)
	select {
	case ch <- 1:
		rt.T(2)
	}
	<-done
	rt.T(9)
}

func receiver(ch chan int, done chan struct{}) {rt.P("fixture.go:20:6 receiver")
	rt.T(5)
	<-ch
	close(done)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowRecv(ch chan int, done chan int) {rt.P("fixture.go:28:6 flowRecv")
	v := <-ch
	done <- v
}

func flow_handoff() {rt.P("fixture.go:33:6 flow_handoff")
	ch := make(chan int)
	done := make(chan int)
	a := source()
	u := 20
	_ = u
	go flowRecv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:47:6 ctrl_1")
	ch := make(chan int)
	done := make(chan int)
	a := 10
	u := source()
	_ = u
	go flowRecv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_handoff": flow_handoff,
	"ctrl_1": ctrl_1,
}
