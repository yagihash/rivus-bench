package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// On a closed channel a receive is ready at once: with the buffered value if there is one
// (ok is true), else with the zero value (ok is false).
func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
	ch := make(chan int, 1)
	if rt.D() {
		ch <- 1
	}
	close(ch)
	select {
	case v, ok := <-ch:
		if ok {
			rt.T(10 + v)
		} else {
			rt.T(3)
		}
	}
	rt.T(9)
}
