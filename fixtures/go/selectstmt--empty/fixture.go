package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// select {} blocks its goroutine for ever, so it is in a goroutine and the run goes on without
// it: the goroutine ends as blocked (DESIGN.md §2.4), neither returning nor panicking. The
// goroutine makes its last mark and tells the spawner before the select, so the order is forced.
func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
	reached := make(chan struct{})
	go hang(reached)
	<-reached
	rt.T(2)
	if rt.D() {
		rt.T(3)
	}
	rt.T(9)
}

func hang(reached chan struct{}) {rt.P("fixture.go:20:6 hang")
	rt.T(5)
	close(reached)
	select {}
}
