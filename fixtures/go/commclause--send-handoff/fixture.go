package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A send clause on an unbuffered channel is ready only once a goroutine is receiving, so
// select waits for it. The receiver makes its mark before it receives, none after.
func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
	ch := make(chan int)
	done := make(chan struct{})
	rt.G(11); go receiver(ch, done)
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
