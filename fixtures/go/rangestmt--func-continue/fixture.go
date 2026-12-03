package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	for v := range numbers {rt.P("fixture.go:7:2 fixture.range1")
		rt.T(10 + v)
		if rt.D() {
			rt.T(3)
			continue
		}
		rt.T(4)
	}
	rt.T(9)
}

func numbers(yield func(int) bool) {rt.P("fixture.go:18:6 numbers")
	rt.T(20)
	for i := 1; i <= 2; i++ {
		rt.T(21)
		if !yield(i) {
			rt.T(22)
			return
		}
		rt.T(23)
	}
	rt.T(24)
}
