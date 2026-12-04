package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

const (
	A = iota + 1
	B
	_
	D
)

func fixture() {rt.P("fixture.go:12:6 fixture")
	rt.T(1)
	n := B
	if rt.D() {
		n = D
	}
	rt.T(10 + n)
	rt.T(9)
}
