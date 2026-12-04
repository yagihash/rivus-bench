package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A send on an unbuffered channel completes when the receiver takes the value. The sender
// makes no mark between its sends and the wait on done.
func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
	ch := make(chan int)
	done := make(chan struct{})
	rt.G(11); go receiver(ch, done)
	ch <- 1
	if rt.D() {
		ch <- 2
	}
	close(ch)
	<-done
	rt.T(9)
}

func receiver(ch chan int, done chan struct{}) {rt.P("fixture.go:21:6 receiver")
	for v := range ch {
		rt.T(10 + v)
	}
	close(done)
}
