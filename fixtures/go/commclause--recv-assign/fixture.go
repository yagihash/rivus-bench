package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The received value goes to an existing variable, not to a new one.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	ch := make(chan int, 1)
	ch <- 1
	v := 5
	if rt.D() {
		v = 6
	}
	select {
	case v = <-ch:
		rt.T(10 + v)
	}
	rt.T(9)
}
