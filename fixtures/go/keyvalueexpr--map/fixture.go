package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

type P struct {
	X, Y int
}

func key(n int) int {rt.P("fixture.go:9:6 key")
	rt.T(5)
	return n
}

func val(n int) int {rt.P("fixture.go:14:6 val")
	rt.T(6)
	return n
}

func fixture() {rt.P("fixture.go:19:6 fixture")
	rt.T(1)
	// Both the key and the value of a map entry are expressions, evaluated in the order written.
	m := map[int]int{
		key(1):
			val(2),
		key(3):
			val(4),
	}
	if rt.D() {
		m[1] = 5
	}
	rt.T(10 + m[1])
	rt.T(10 + m[3])
	rt.T(9)
}
