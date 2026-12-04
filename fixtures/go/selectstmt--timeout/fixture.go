package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"time"
)

// A timeout case. Only one case is ready when select runs: with the decision true ch holds
// a value and the timer is an hour away; with it false ch is empty and the timer is a
// millisecond away, so the timer is the only way out.
func fixture() {rt.P("fixture.go:11:6 fixture")
	rt.T(1)
	ch := make(chan int, 1)
	if rt.D() {
		ch <- 1
		select {
		case v := <-ch:
			rt.T(10 + v)
		case <-time.After(time.Hour):
			rt.T(4)
		}
	} else {
		select {
		case v := <-ch:
			rt.T(10 + v)
		case <-time.After(time.Millisecond):
			rt.T(3)
		}
	}
	rt.T(9)
}
