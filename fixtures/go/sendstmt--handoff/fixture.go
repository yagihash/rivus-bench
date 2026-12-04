package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A send on an unbuffered channel completes when the receiver takes the value: the receiver
// marks before each receive and the sender after each send, so the marks come receiver,
// sender, receiver, sender. On a buffered channel the sender could mark first. After each
// receive the receiver waits on ack, which the sender takes after its mark, so the two
// goroutines never mark at the same time.
func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
	ch := make(chan int)
	ack := make(chan struct{})
	done := make(chan struct{})
	rt.G(15); go receiver(ch, ack, done)
	ch <- 1
	rt.T(2)
	<-ack
	if rt.D() {
		ch <- 2
		rt.T(3)
		<-ack
	}
	close(ch)
	<-done
	rt.T(9)
}

func receiver(ch chan int, ack chan struct{}, done chan struct{}) {rt.P("fixture.go:29:6 receiver")
	for {
		rt.T(10)
		_, ok := <-ch
		if !ok {
			break
		}
		ack <- struct{}{}
	}
	close(done)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_handoff_recv() {rt.P("fixture.go:43:6 flow_handoff_recv")
	ch := make(chan int)
	a := source()
	b := 20
	_ = b
	rt.G(48); go func() {rt.P("fixture.go:48:15 func-lit")
		ch <- a
	}()
	r := <-ch
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:55:6 ctrl_1")
	ch := make(chan int)
	a := 10
	b := source()
	_ = b
	rt.G(60); go func() {rt.P("fixture.go:60:15 func-lit")
		ch <- a
	}()
	r := <-ch
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_handoff_recv": flow_handoff_recv,
	"ctrl_1": ctrl_1,
}
