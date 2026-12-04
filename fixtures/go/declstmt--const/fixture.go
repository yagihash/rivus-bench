package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A local const group repeats the previous expression, and iota counts the specs.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	const (
		a = iota + 1
		b
		c
	)
	const k = 7
	if rt.D() {
		rt.T(10 + c)
	}
	rt.T(10 + k)
}
