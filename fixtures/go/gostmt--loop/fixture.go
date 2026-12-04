package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"


// One goroutine per iteration, each handed back before the next iteration starts.
func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
	done := make(chan int)
	for i := 0; i < 2 && rt.D(); i++ {
		rt.T(2)
		rt.G(12); go note(i, done)
		rt.T(10 + <-done)
	}
	rt.T(9)
}

func note(n int, done chan int) {rt.P("fixture.go:18:6 note")
	rt.T(20 + n)
	done <- n
}
