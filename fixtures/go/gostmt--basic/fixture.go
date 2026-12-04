package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	done := make(chan struct{})
	rt.G(8); go worker(done)
	<-done
	rt.T(2)
}

func worker(done chan struct{}) {rt.P("fixture.go:13:6 worker")
	rt.T(5)
	if rt.D() {
		rt.T(6)
	}
	close(done)
}
