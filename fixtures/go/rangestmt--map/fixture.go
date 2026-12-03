package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// Every variant ranges over a value of K=2 elements (the map: see below). The body marks
// the iteration (10+i for the iteration at index i) and asks two decisions: the first
// can `continue`, the second can `break`, so both iterations and an early exit are
// explored. 2 decisions x K=2 iterations = 4 rt.D() calls per run (limit 6).
func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
	// Go's map iteration order is random by specification. A map with exactly one entry
	// has only one order, so this fixture stays deterministic. It has one iteration
	// only (K=2 cannot be used), so the mark is always 10.
	for range map[string]int{"k": 1} {
		i := 0
		rt.T(10 + i)
		if rt.D() {
			continue
		}
		rt.T(20 + i)
		if rt.D() {
			break
		}
		rt.T(30 + i)
	}
	rt.T(9)
}
