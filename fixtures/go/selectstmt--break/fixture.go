package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// break in a select clause leaves the select, not the loop around it.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	for i := 0; i < 2 && rt.D(); i++ {
		ch := make(chan int, 1)
		ch <- i
		select {
		case v := <-ch:
			rt.T(10 + v)
			if rt.D() {
				rt.T(3)
				break
			}
			rt.T(4)
		}
		rt.T(5)
	}
	rt.T(9)
}
