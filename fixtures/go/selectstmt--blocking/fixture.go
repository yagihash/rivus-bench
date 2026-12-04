package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// select waits until a goroutine sends. The case on quit is never ready, so the send is the
// only way out; the goroutine makes a mark before its send, none after.
func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
	ch := make(chan int)
	quit := make(chan struct{})
	rt.G(11); go sender(ch)
	select {
	case v := <-ch:
		rt.T(10 + v)
	case <-quit:
		rt.T(3)
	}
	rt.T(9)
}

func sender(ch chan int) {rt.P("fixture.go:21:6 sender")
	rt.T(5)
	v := 1
	if rt.D() {
		v = 2
	}
	ch <- v
}
