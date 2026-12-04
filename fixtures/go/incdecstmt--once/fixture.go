package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The index operand is evaluated once although xs[i]++ reads and writes the element.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	xs := []int{0, 0}
	xs[next()]++
	rt.T(10 + xs[1])
}

func next() int {rt.P("fixture.go:13:6 next")
	rt.T(2)
	return 1
}
