package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// In a const group a spec without an expression repeats the one before it, with iota
// counting the specs, also those named _.
const (
	a = iota + 1
	b
	_
	d
)

const (
	kb = 1 << (10 * (iota + 1))
	mb
)

func fixture() {rt.P("fixture.go:19:6 fixture")
	rt.T(1)
	if rt.D() {
		rt.T(10 + b)
	}
	rt.T(10 + d)
	if rt.D() {
		rt.T(10 + mb/kb)
	}
}
