package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// x op= y reads x, applies op and stores; a division by zero panics before the store.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	x, y := 7, 2
	if rt.D() {
		y = 0
	}
	x += 3
	x <<= 1
	x &^= 2
	s := "a"
	s += "b"
	rt.T(10 + len(s))
	x /= y
	rt.T(10 + x)
}
