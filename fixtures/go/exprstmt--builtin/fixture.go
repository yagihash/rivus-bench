package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// Only some builtins may stand as statements: delete changes the map, panic leaves the function.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	m := map[string]int{"k": 1}
	delete(m, "k")
	rt.T(10 + len(m))
	if rt.D() {
		panic("boom")
	}
	rt.T(9)
}
