package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {defer rt.P("fixture.go:5:6 fixture")()
	rt.T(1)
	ch := make(chan int, 2)
	ch <- 1
	ch <- 2
	close(ch)
	for v := range ch {
		rt.T(10 + v)
		if rt.D() {
			rt.T(3)
			continue
		}
		rt.T(4)
		if rt.D() {
			rt.T(5)
			break
		}
		rt.T(6)
	}
	rt.T(9)
}
