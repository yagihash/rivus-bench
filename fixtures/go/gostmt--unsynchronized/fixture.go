package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"


// Nothing orders the two goroutines, nor them and the spawner: their marks interleave as the
// scheduler happens to (the truth leaves the whole-run sequences out). Each goroutine's own
// marks are in order, and each function is one goroutine, so its sequence is the same in every
// run. The spawner waits for each goroutine to start (its probe has run) before the next go
// statement, and for both to finish; only the spawner calls rt.D.
func fixture() {rt.P("fixture.go:11:6 fixture")
	rt.T(1)
	startedL := make(chan struct{})
	startedR := make(chan struct{})
	doneL := make(chan struct{})
	doneR := make(chan struct{})
	go left(startedL, doneL)
	<-startedL
	go right(startedR, doneR)
	<-startedR
	rt.T(2)
	if rt.D() {
		rt.T(3)
	}
	<-doneL
	<-doneR
	rt.T(9)
}

func left(started, done chan struct{}) {rt.P("fixture.go:30:6 left")
	close(started)
	rt.T(10)
	rt.T(11)
	close(done)
}

func right(started, done chan struct{}) {rt.P("fixture.go:37:6 right")
	close(started)
	rt.T(20)
	rt.T(21)
	close(done)
}
