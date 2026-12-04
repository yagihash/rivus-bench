package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// default is written first but is taken only when no other clause is ready.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	ch := make(chan int, 1)
	if rt.D() {
		ch <- 1
	}
	select {
	default:
		rt.T(3)
	case v := <-ch:
		rt.T(10 + v)
	}
	rt.T(9)
}
