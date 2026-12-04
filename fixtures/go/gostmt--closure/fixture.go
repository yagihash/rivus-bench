package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"


// The goroutine runs a function literal that writes a variable of the spawner; the
// spawner reads it after the hand-off.
func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
	x := 1
	done := make(chan struct{})
	rt.G(12); go func() {rt.P("fixture.go:12:15 func-lit")
		rt.T(5)
		if rt.D() {
			x = 2
		}
		close(done)
	}()
	<-done
	rt.T(10 + x)
}
