package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A function literal called where it is written.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	func() {rt.P("fixture.go:8:2 func-lit")
		rt.T(2)
	}()
	if rt.D() {
		func() {rt.P("fixture.go:12:3 func-lit")
			rt.T(3)
		}()
	}
	rt.T(9)
}
