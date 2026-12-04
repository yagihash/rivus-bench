package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The send case is ready when the buffer has room; the decision fills it first.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	ch := make(chan int, 1)
	if rt.D() {
		ch <- 1
	}
	select {
	case ch <- 2:
		rt.T(2)
	default:
		rt.T(3)
	}
	rt.T(9)
}
