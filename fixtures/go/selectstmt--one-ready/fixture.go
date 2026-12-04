package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// Two receive cases, but only one channel holds a value: the decision says which.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	a := make(chan int, 1)
	b := make(chan int, 1)
	if rt.D() {
		a <- 1
	} else {
		b <- 2
	}
	select {
	case v := <-a:
		rt.T(10 + v)
	case v := <-b:
		rt.T(10 + v)
	}
	rt.T(9)
}
