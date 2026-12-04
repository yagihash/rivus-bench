package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"


// The arguments of the go statement are evaluated by the spawner, when the statement runs
// (1); the spawner changes x afterwards and the goroutine still has the old value.
func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
	x := 1
	done := make(chan struct{})
	rt.G(12); go note(x, done)
	x = 2
	if rt.D() {
		x = 3
	}
	<-done
	rt.T(10 + x)
}

func note(n int, done chan struct{}) {rt.P("fixture.go:21:6 note")
	rt.T(10 + n)
	close(done)
}
