package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A case on a nil channel is never ready, so the other case is the one that runs.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	var none chan int
	ch := make(chan int, 1)
	ch <- 1
	select {
	case v := <-none:
		rt.T(10 + v)
	case v := <-ch:
		rt.T(20 + v)
		if rt.D() {
			rt.T(3)
		}
	}
	rt.T(9)
}
