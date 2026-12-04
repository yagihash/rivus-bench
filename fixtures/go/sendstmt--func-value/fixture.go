package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The value sent is a function; the receiving goroutine calls it, so the caller of first
// or second is the receiver, at the call f().
func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
	ch := make(chan func(), 1)
	done := make(chan struct{})
	rt.G(11); go run(ch, done)
	if rt.D() {
		ch <- first
	} else {
		ch <- second
	}
	<-done
	rt.T(9)
}

func run(ch chan func(), done chan struct{}) {rt.P("fixture.go:21:6 run")
	f := <-ch
	f()
	close(done)
}

func first() {rt.P("fixture.go:27:6 first")
	rt.T(10)
}

func second() {rt.P("fixture.go:31:6 second")
	rt.T(20)
}
