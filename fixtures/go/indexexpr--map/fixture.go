package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	m := map[string]int{"a": 1}
	k := "a"
	if rt.D() {
		k = "b"
	}
	// A missing key gives the zero value; the comma-ok form tells it from a stored zero.
	v, ok := m[k]
	rt.T(10 + v)
	if ok {
		rt.T(2)
	} else {
		rt.T(3)
	}
	rt.T(9)
}
