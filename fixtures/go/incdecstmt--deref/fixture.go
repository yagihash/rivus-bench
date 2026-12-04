package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// p.n++ reads and writes through the pointer; a nil pointer panics.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	var p *counter
	if rt.D() {
		p = &counter{}
	}
	p.n++
	rt.T(10 + p.n)
}

type counter struct{ n int }
