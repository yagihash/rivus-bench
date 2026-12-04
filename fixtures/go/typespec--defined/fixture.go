package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A defined type has the methods declared for it, and none of its underlying type's.
type celsius float64

func (c celsius) warm() bool {rt.P("fixture.go:8:18 celsius.warm")
	rt.T(2)
	return c > 20
}

func fixture() {rt.P("fixture.go:13:6 fixture")
	rt.T(1)
	c := celsius(10)
	if rt.D() {
		c = 25
	}
	if c.warm() {
		rt.T(3)
	}
}
