package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// Nothing is ready unless the decision put a value into ch; then the receive is the only
// ready case and default is not taken.
func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
	ch := make(chan int, 1)
	if rt.D() {
		ch <- 1
	}
	select {
	case v := <-ch:
		rt.T(10 + v)
	default:
		rt.T(3)
	}
	rt.T(9)
}
