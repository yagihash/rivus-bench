package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func first() {rt.P("fixture.go:5:6 first")
	rt.T(10)
}

func second() {rt.P("fixture.go:9:6 second")
	rt.T(20)
}

// A channel type has no behaviour of its own; what it adds is a queue between a send and
// a receive. The buffered channel keeps this in one goroutine (no scheduling order): the
// functions come out in the order they were sent, and the range ends at the close.
func fixture() {rt.P("fixture.go:16:6 fixture")
	rt.T(1)
	ch := make(chan func(), 2)
	ch <- first
	if rt.D() {
		ch <- second
	}
	close(ch)
	rt.T(2)
	for f := range ch {
		f()
	}
	rt.T(9)
}
