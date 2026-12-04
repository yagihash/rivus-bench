package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A call used as a statement: the result is dropped, the call still runs.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	work(1)
	if rt.D() {
		work(2)
	}
	rt.T(9)
}

func work(n int) int {rt.P("fixture.go:15:6 work")
	rt.T(10 + n)
	return n
}
