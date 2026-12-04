package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// := declares new variables; in an inner scope it declares another variable of the same
// name, and in a list with at least one new name it assigns the old ones.
func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
	a := value(1)
	if rt.D() {
		a := value(2)
		rt.T(10 + a)
	}
	b, a := value(3), 4
	rt.T(10 + a + b)
}

func value(n int) int {rt.P("fixture.go:18:6 value")
	rt.T(20 + n)
	return n
}
