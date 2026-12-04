package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// Two goroutines send on one unbuffered channel and the spawner receives twice: which send
// completes first is up to the scheduler. The spawner marks the sum, which does not depend on the
// order, and each sender marks around its own send, so every function has one sequence in every
// run (the whole-run sequences are left out). The spawner waits for each sender to start before
// the next go statement; the receives end both sends.
func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
	startedA := make(chan struct{})
	startedB := make(chan struct{})
	ch := make(chan int)
	go senderA(ch, startedA)
	<-startedA
	go senderB(ch, startedB)
	<-startedB
	first := <-ch
	second := <-ch
	rt.T(10 + first + second)
}

func senderA(ch chan int, started chan struct{}) {rt.P("fixture.go:24:6 senderA")
	close(started)
	rt.T(5)
	ch <- 1
	rt.T(6)
}

func senderB(ch chan int, started chan struct{}) {rt.P("fixture.go:31:6 senderB")
	close(started)
	rt.T(7)
	ch <- 2
	rt.T(8)
}
