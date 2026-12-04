package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	ch := make(chan int, 1)
	ch <- 1
	select {
	case v := <-ch:
		rt.T(10 + v)
		if rt.D() {
			rt.T(3)
		}
	}
	rt.T(9)
}
