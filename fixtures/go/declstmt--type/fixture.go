package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A local type declaration, also inside a branch.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	type pair struct{ a, b int }
	p := pair{1, 2}
	if rt.D() {
		type pair struct{ n int }
		q := pair{5}
		rt.T(10 + q.n)
	}
	rt.T(10 + p.a + p.b)
}
