package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// An alias is the same type: its method set is the original's, and the call goes to the same method.
type celsius float64

type temp = celsius

func (c celsius) warm() bool {rt.P("fixture.go:10:18 celsius.warm")
	rt.T(2)
	return c > 20
}

func fixture() {rt.P("fixture.go:15:6 fixture")
	rt.T(1)
	var t temp = 10
	if rt.D() {
		t = 25
	}
	if t.warm() {
		rt.T(3)
	}
}
