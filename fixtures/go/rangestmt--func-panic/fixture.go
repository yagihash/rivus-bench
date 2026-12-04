package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The panic in the body unwinds through yield and the iterator's defer; the defer in
// the body belongs to fixture and runs when it exits.
func fixture() {defer rt.P("fixture.go:7:6 fixture")()
	rt.T(1)
	defer func() {defer rt.P("fixture.go:9:8 func-lit")()
		rt.T(6)
		if rt.D() {
			recover()
		}
	}(); defer rt.S(9)
	for v := range numbers {defer rt.P("fixture.go:15:2 range-body")()
		rt.T(10 + v)
		defer note(v); defer rt.S(17)
		if rt.D() {
			panic("boom")
		}
		rt.T(4)
	}
	rt.T(9)
}

func note(n int) {defer rt.P("fixture.go:26:6 note")()
	rt.T(30 + n)
}

func numbers(yield func(int) bool) {defer rt.P("fixture.go:30:6 numbers")()
	rt.T(20)
	defer func() {defer rt.P("fixture.go:32:8 func-lit")()
		rt.T(25)
	}(); defer rt.S(32)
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
