package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// m[k]++ on a nil map reads zero and then panics on the store; on a map it counts.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	var m map[string]int
	if rt.D() {
		m = map[string]int{}
	}
	m["k"]++
	rt.T(10 + m["k"])
}
