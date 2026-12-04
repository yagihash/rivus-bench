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
