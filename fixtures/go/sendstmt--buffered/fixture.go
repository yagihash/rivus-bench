package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A send into a buffered channel does not wait; the values come out in the order they
// went in.
func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
	ch := make(chan int, 2)
	ch <- 1
	if rt.D() {
		ch <- 2
	}
	rt.T(2)
	for len(ch) > 0 {
		rt.T(10 + <-ch)
	}
	rt.T(9)
}
